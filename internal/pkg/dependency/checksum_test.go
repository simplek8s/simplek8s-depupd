package dependency_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
)

const (
	testShaA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testShaB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	testShaC = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

var testWrapper = []byte(`#!/usr/bin/env sh
set -e

INSTALL_VERSION="1.2.3"

case "$(uname -m)" in
x86_64)
    INSTALL_ARCH="amd64"
    EXPECTED_SHA256="` + testShaA + `"
    ;;
aarch64)
    INSTALL_ARCH="arm64"
    EXPECTED_SHA256="` + testShaB + `"
    ;;
*)
    echo "unsupported architecture" >&2
    exit 1
    ;;
esac
`)

const testWrapperFile = "rootfs-overlay/usr/local/bin/wrapper"

func TestFetchCommittedChecksums(t *testing.T) {
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		testWrapperFile: testWrapper,
	})

	checksums, err := dependency.FetchCommittedChecksums(dependency.Params{Workdir: workdir}, testWrapperFile)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"x86_64":  testShaA,
		"aarch64": testShaB,
	}
	if len(checksums) != len(want) {
		t.Fatalf("got %d checksums, want %d: %v", len(checksums), len(want), checksums)
	}
	for label, checksum := range want {
		if checksums[label] != checksum {
			t.Errorf("got %q for %q, want %q", checksums[label], label, checksum)
		}
	}
}

// testTopLevelWrapper has no case branch: like check-config.sh it pins a
// single artifact.
var testTopLevelWrapper = []byte(`#!/usr/bin/env sh
set -e

INSTALL_TAG="docker-v1.2.3"
EXPECTED_SHA256="` + testShaC + `"
`)

func TestFetchCommittedChecksumsTopLevel(t *testing.T) {
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		testWrapperFile: testTopLevelWrapper,
	})

	checksums, err := dependency.FetchCommittedChecksums(dependency.Params{Workdir: workdir}, testWrapperFile)
	if err != nil {
		t.Fatal(err)
	}

	if len(checksums) != 1 {
		t.Fatalf("got %d checksums, want 1: %v", len(checksums), checksums)
	}
	if got := checksums[dependency.ChecksumLabelTopLevel]; got != testShaC {
		t.Fatalf("got %q, want %q", got, testShaC)
	}
}

func TestSetChecksums(t *testing.T) {
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		testWrapperFile: testWrapper,
	})

	err := dependency.SetChecksums(workdir, []string{testWrapperFile}, map[string]string{
		"x86_64":  testShaB,
		"aarch64": testShaA,
	})
	if err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(filepath.Join(workdir, testWrapperFile))
	if err != nil {
		t.Fatal(err)
	}
	got := string(content)

	// Each label keeps its own hash, and the rest of the wrapper is untouched.
	if !strings.Contains(got, fmt.Sprintf("x86_64)\n    INSTALL_ARCH=\"amd64\"\n    EXPECTED_SHA256=%q\n", testShaB)) {
		t.Errorf("x86_64 branch not updated, got:\n%s", got)
	}
	if !strings.Contains(got, fmt.Sprintf("aarch64)\n    INSTALL_ARCH=\"arm64\"\n    EXPECTED_SHA256=%q\n", testShaA)) {
		t.Errorf("aarch64 branch not updated, got:\n%s", got)
	}
	if !strings.HasPrefix(got, "#!/usr/bin/env sh\n") || !strings.HasSuffix(got, "esac\n") {
		t.Errorf("wrapper structure changed, got:\n%s", got)
	}
}

func TestSetChecksumsMissingLabel(t *testing.T) {
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		testWrapperFile: testWrapper,
	})

	err := dependency.SetChecksums(workdir, []string{testWrapperFile}, map[string]string{
		"x86_64": testShaA,
	})
	if err == nil {
		t.Fatal("want an error for the missing aarch64 checksum")
	}
	if !strings.Contains(err.Error(), `"aarch64"`) {
		t.Fatalf("error does not name the missing label: %v", err)
	}
}

func TestSetChecksumsWithoutAssignments(t *testing.T) {
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		testWrapperFile: []byte("#!/usr/bin/env sh\nset -e\n"),
	})

	err := dependency.SetChecksums(workdir, []string{testWrapperFile}, map[string]string{
		dependency.ChecksumLabelTopLevel: testShaA,
	})
	if err == nil {
		t.Fatal("want an error for a wrapper without EXPECTED_SHA256")
	}
}

func TestFetchChecksums(t *testing.T) {
	artifact := "the artifact body"
	sum := sha256.Sum256([]byte(artifact))
	artifactSha := hex.EncodeToString(sum[:])

	mux := http.NewServeMux()
	mux.HandleFunc("/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  file-a.tar.gz\n%s *file-b.tar.gz\n", testShaA, testShaB)
	})
	mux.HandleFunc("/pgp.sha256sum", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "-----BEGIN PGP SIGNED MESSAGE-----\nHash: SHA512\n\n%s  file-a.tar.gz\n-----BEGIN PGP SIGNATURE-----\n...\n-----END PGP SIGNATURE-----\n", testShaC)
	})
	mux.HandleFunc("/bare.sha256", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, testShaC)
	})
	mux.HandleFunc("/artifact", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, artifact)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	checksums, err := dependency.FetchChecksums([]dependency.ChecksumTarget{
		{Label: "a", URL: server.URL + "/checksums.txt", Asset: "file-a.tar.gz"},
		{Label: "b", URL: server.URL + "/checksums.txt", Asset: "file-b.tar.gz"},
		{Label: "pgp", URL: server.URL + "/pgp.sha256sum", Asset: "file-a.tar.gz"},
		{Label: "bare", URL: server.URL + "/bare.sha256"},
		{Label: "hashed", URL: server.URL + "/artifact", Hash: true},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"a":      testShaA,
		"b":      testShaB,
		"pgp":    testShaC,
		"bare":   testShaC,
		"hashed": artifactSha,
	}
	for label, checksum := range want {
		if checksums[label] != checksum {
			t.Errorf("got %q for %q, want %q", checksums[label], label, checksum)
		}
	}
}

func TestFetchChecksumsUnknownAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  other.tar.gz\n", testShaA)
	}))
	defer server.Close()

	_, err := dependency.FetchChecksums([]dependency.ChecksumTarget{
		{Label: "a", URL: server.URL, Asset: "file-a.tar.gz"},
	})
	if err == nil {
		t.Fatal("want an error for an unknown asset")
	}
}

func TestFetchChecksumsNoTargets(t *testing.T) {
	if _, err := dependency.FetchChecksums(nil); err == nil {
		t.Fatal("want an error without targets")
	}
}
