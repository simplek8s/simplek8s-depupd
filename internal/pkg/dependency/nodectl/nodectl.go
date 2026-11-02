package nodectl

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
)

type DependencyNodectl struct {
	dependency.Dependency
}

const Name string = "nodectl"

const stableUrl = "https://dl.simplek8s.org/simplek8s-nodectl/stable"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/nodectl",
}

// The version is the UTC build timestamp, not a semver: YYYYMMDDHHMM.
var rInstallVersion = regexp.MustCompile(`^INSTALL_VERSION="(?P<version>\d{12})"$`)

// rSumLine matches one line of the published SHA256SUMS file, e.g.
// `d89ade8d... *nodectl.202611021727.x86-64`.
var rSumLine = regexp.MustCompile(`^(?P<checksum>[0-9a-f]{64})[ \t]+\*?nodectl\.(?P<version>\d{12})\.(?P<arch>x86-64|arm64)$`)

func (d *DependencyNodectl) Name() string {
	return Name
}

func (d *DependencyNodectl) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), rInstallVersion)
}

// fetchSums returns version -> arch -> checksum from the published SHA256SUMS
// file, which also tells which versions exist.
func (d *DependencyNodectl) fetchSums() (map[string]map[string]string, error) {
	body, err := dependency.FetchURL(stableUrl + "/SHA256SUMS")
	if err != nil {
		return nil, err
	}

	sums := map[string]map[string]string{}
	for _, line := range strings.Split(string(body), "\n") {
		match := rSumLine.FindStringSubmatch(strings.TrimSpace(line))
		if match == nil {
			continue
		}

		version := match[rSumLine.SubexpIndex("version")]
		if sums[version] == nil {
			sums[version] = map[string]string{}
		}
		sums[version][match[rSumLine.SubexpIndex("arch")]] = match[rSumLine.SubexpIndex("checksum")]
	}

	return sums, nil
}

// FetchLatestVersion returns the newest release published for both
// architectures.
func (d *DependencyNodectl) FetchLatestVersion(params dependency.Params) (string, error) {
	sums, err := d.fetchSums()
	if err != nil {
		return "", err
	}

	var latest string
	for version, arches := range sums {
		if _, ok := arches["x86-64"]; !ok {
			continue
		}
		if _, ok := arches["arm64"]; !ok {
			continue
		}
		// Fixed width timestamps compare lexicographically.
		if version > latest {
			latest = version
		}
	}

	if latest == "" {
		return "", fmt.Errorf("can not find a release for every architecture in %q", stableUrl+"/SHA256SUMS")
	}
	return latest, nil
}

func (d *DependencyNodectl) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		rInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

func (d *DependencyNodectl) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	url := stableUrl + "/SHA256SUMS"
	return dependency.FetchChecksums([]dependency.ChecksumTarget{
		{Label: "x86_64", URL: url, Asset: fmt.Sprintf("nodectl.%s.x86-64", version)},
		{Label: "aarch64", URL: url, Asset: fmt.Sprintf("nodectl.%s.arm64", version)},
	})
}

func (d *DependencyNodectl) Files() []string {
	return files
}

func (d *DependencyNodectl) GetCommitMessageFormat() string {
	return "rootfs: update " + Name + " to %s"
}

func (d *DependencyNodectl) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch committed dependency version
	currentVersions, err := d.FetchCommittedVersion(params)
	if err != nil {
		panic(err)
	}

	// Fetch latest online dependency version
	newVersion, err = d.FetchLatestVersion(params)
	if err != nil {
		panic(err)
	}

	for _, currentVersion := range currentVersions {
		updateAvailable = dependency.CompareVersions(currentVersion, newVersion)
		if updateAvailable {
			return true, currentVersion, newVersion, nil
		}
	}
	return false, newVersion, newVersion, nil
}
