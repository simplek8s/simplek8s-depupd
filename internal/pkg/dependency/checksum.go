package dependency

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The self-replacing installers of the image (rootfs-overlay/usr/share/factory
// in simplek8s-buildroot) pin the sha256 of every artifact they download in an
// EXPECTED_SHA256 assignment inside a `case "$(uname -m)"` branch. Bumping
// INSTALL_VERSION without bumping those hashes makes every installer fail
// with a checksum mismatch, so both travel together.

// ChecksumLabelTopLevel is the label of an EXPECTED_SHA256 assignment that
// does not live inside a `case` branch, such as the one of check-config.sh.
const ChecksumLabelTopLevel = ""

// RegExpChecksum matches an EXPECTED_SHA256 assignment.
var RegExpChecksum = regexp.MustCompile(`^EXPECTED_SHA256="(?P<checksum>[0-9a-f]{64})"$`)

// RegExpSha256 matches a bare sha256, as served by the per-artifact checksum
// files (dl.k8s.io, cri-tools ...).
var RegExpSha256 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// RegExpCaseLabel matches the label of a `case` branch, e.g. `x86_64)` or
// `kubectl-x86_64)`.
var RegExpCaseLabel = regexp.MustCompile(`^(?P<label>[A-Za-z0-9_.-]+)\)$`)

// RegExpChecksumLine matches one line of a sha256 file, in the usual
// `<checksum>  <filename>` (or `<checksum> *<filename>`) format.
var RegExpChecksumLine = regexp.MustCompile(`^(?P<checksum>[0-9a-f]{64})[ \t]+\*?(?P<filename>.+)$`)

// ChecksumTarget describes where the expected sha256 of one wrapper case
// label comes from.
type ChecksumTarget struct {
	// Label of the wrapper `case` branch, e.g. "kubectl-x86_64", or
	// ChecksumLabelTopLevel for an assignment outside a branch.
	Label string
	// URL of the checksum file, or of the artifact itself when Hash is set.
	URL string
	// Asset name to look up in the checksum file. An empty Asset means that
	// URL serves the bare checksum.
	Asset string
	// Hash makes URL point at the artifact itself, whose sha256 is computed
	// locally. Only for artifacts without a published checksum file.
	Hash bool
}

type checksumSlot struct {
	line  int
	label string
	value string
}

// FetchChecksums resolves every target to its sha256, keyed by label. Targets
// sharing an URL download it once.
func FetchChecksums(targets []ChecksumTarget) (map[string]string, error) {
	if len(targets) == 0 {
		return nil, fmt.Errorf("no checksum target")
	}

	bodies := map[string][]byte{}
	result := make(map[string]string, len(targets))

	for _, target := range targets {
		body, ok := bodies[target.URL]
		if !ok {
			var err error
			body, err = FetchURL(target.URL)
			if err != nil {
				return nil, err
			}
			bodies[target.URL] = body
		}

		var checksum string
		var err error
		switch {
		case target.Hash:
			checksum = sha256Of(body)
		case target.Asset == "":
			checksum = strings.TrimSpace(string(body))
			if !isSha256(checksum) {
				return nil, fmt.Errorf("%q does not contain a bare sha256", target.URL)
			}
		default:
			checksum, err = lookupChecksum(string(body), target.Asset)
			if err != nil {
				return nil, fmt.Errorf("%w in %q", err, target.URL)
			}
		}

		result[target.Label] = strings.ToLower(checksum)
	}

	return result, nil
}

// FetchCommittedChecksums returns label -> checksum of every EXPECTED_SHA256
// assignment of filename.
func FetchCommittedChecksums(params Params, filename string) (map[string]string, error) {
	slots, _, err := scanChecksums(filepath.Join(params.Workdir, filename))
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(slots))
	for _, slot := range slots {
		result[slot.label] = slot.value
	}
	return result, nil
}

// SetChecksums replaces every EXPECTED_SHA256 assignment of files with the
// value its label has in checksums. Labels are the `case` branch they belong
// to, so a wrapper serving several binaries and architectures keeps every
// hash aligned with its own artifact.
func SetChecksums(workdir string, files []string, checksums map[string]string) error {
	for _, file := range files {
		path := filepath.Join(workdir, file)

		slots, lines, err := scanChecksums(path)
		if err != nil {
			return err
		}
		if len(slots) == 0 {
			return fmt.Errorf("can not find any EXPECTED_SHA256 in %q", path)
		}

		changed := false
		for _, slot := range slots {
			want, ok := checksums[slot.label]
			if !ok {
				return fmt.Errorf("%q: no checksum for label %q", path, slot.label)
			}
			if want == slot.value {
				continue
			}
			// Replace only the hash, keeping the assignment formatting.
			lines[slot.line] = strings.Replace(lines[slot.line], slot.value, strings.ToLower(want), 1)
			changed = true
		}

		if !changed {
			continue
		}

		err = os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

// scanChecksums returns the EXPECTED_SHA256 assignments of filename in order,
// along with the whole file split in lines so a caller can rewrite them in
// place.
func scanChecksums(filename string) ([]checksumSlot, []string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, nil, err
	}

	lines := strings.Split(string(content), "\n")
	var slots []checksumSlot
	label := ""

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if label == ChecksumLabelTopLevel {
			if match := RegExpCaseLabel.FindStringSubmatch(trimmed); match != nil {
				label = match[RegExpCaseLabel.SubexpIndex("label")]
				continue
			}
		}
		if trimmed == ";;" {
			label = ChecksumLabelTopLevel
			continue
		}
		if match := RegExpChecksum.FindStringSubmatch(trimmed); match != nil {
			slots = append(slots, checksumSlot{
				line:  i,
				label: label,
				value: match[RegExpChecksum.SubexpIndex("checksum")],
			})
		}
	}

	return slots, lines, nil
}

// lookupChecksum finds the checksum of filename in a sha256 file body. Both
// the usual `<checksum>  <filename>` format and PGP-signed bodies (whose
// headers are ignored) are supported.
func lookupChecksum(body string, filename string) (string, error) {
	for line := range strings.SplitSeq(body, "\n") {
		match := RegExpChecksumLine.FindStringSubmatch(strings.TrimSpace(line))
		if match == nil {
			continue
		}
		name := strings.TrimSpace(match[RegExpChecksumLine.SubexpIndex("filename")])
		if name == filename || filepath.Base(name) == filename {
			return match[RegExpChecksumLine.SubexpIndex("checksum")], nil
		}
	}
	return "", fmt.Errorf("can not find checksum of %q", filename)
}

func sha256Of(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func isSha256(value string) bool {
	return RegExpSha256.MatchString(value)
}
