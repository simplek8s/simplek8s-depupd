package nodectl

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
)

func TestName(t *testing.T) {
	d := DependencyNodectl{}

	want := "nodectl"
	got := d.Name()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"rootfs-overlay/usr/share/factory/usr/local/bin/nodectl"}
	d := DependencyNodectl{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchLatestVersion(t *testing.T) {
	d := DependencyNodectl{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	if !rInstallVersion.MatchString(`INSTALL_VERSION="` + version + `"`) {
		t.Fatalf("%s does not match %s", version, rInstallVersion)
	}
}

var testCurrentVersion = "202601010000"

var testFileCurrentVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_VERSION="` + testCurrentVersion + `"

case "$(uname -m)" in
x86_64)
    INSTALL_ARCH="x86-64"
    EXPECTED_SHA256="0000000000000000000000000000000000000000000000000000000000000001"
    ;;
aarch64)
    INSTALL_ARCH="arm64"
    EXPECTED_SHA256="0000000000000000000000000000000000000000000000000000000000000002"
    ;;
*)
    echo "nodectl: unsupported architecture: $(uname -m)" >&2
    exit 1
    ;;
esac
`)

func TestFetchCommittedVersion(t *testing.T) {
	d := DependencyNodectl{}
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		d.Files()[0]: testFileCurrentVersion,
	})

	versions, err := d.FetchCommittedVersion(dependency.Params{
		Workdir: workdir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range versions {
		if version != testCurrentVersion {
			t.Fatalf("got %q, want %q", version, testCurrentVersion)
		}
	}
}

var testNewVersion = "202602020000"

var testFileNewVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_VERSION="` + testNewVersion + `"

case "$(uname -m)" in
x86_64)
    INSTALL_ARCH="x86-64"
    EXPECTED_SHA256="0000000000000000000000000000000000000000000000000000000000000001"
    ;;
aarch64)
    INSTALL_ARCH="arm64"
    EXPECTED_SHA256="0000000000000000000000000000000000000000000000000000000000000002"
    ;;
*)
    echo "nodectl: unsupported architecture: $(uname -m)" >&2
    exit 1
    ;;
esac
`)

func TestSetVersion(t *testing.T) {
	d := DependencyNodectl{}
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		d.Files()[0]: testFileCurrentVersion,
	})

	if err := d.SetVersion(workdir, testNewVersion); err != nil {
		t.Error(err)
	}
	c, err := os.ReadFile(filepath.Join(workdir, d.Files()[0]))
	if err != nil {
		t.Error(err)
	}
	if !bytes.Equal(c, testFileNewVersion) {
		t.Errorf("unexpected value, want %q, got %q", testFileNewVersion, string(c))
	}
}

func TestFetchLatestChecksums(t *testing.T) {
	d := DependencyNodectl{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	checksums, err := d.FetchLatestChecksums(dependency.Params{}, version)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"x86_64", "aarch64"}
	if len(checksums) != len(want) {
		t.Fatalf("got %d checksums, want %d: %v", len(checksums), len(want), checksums)
	}
	for _, label := range want {
		if !dependency.RegExpSha256.MatchString(checksums[label]) {
			t.Fatalf("%q is not a sha256: %q", label, checksums[label])
		}
	}
}

func TestGetCommitMessageFormat(t *testing.T) {
	d := DependencyNodectl{}
	want := "rootfs: update nodectl to %s"
	got := d.GetCommitMessageFormat()
	if got != want {
		t.Errorf("unexpected value, want %q, got %q", want, got)
	}
}
