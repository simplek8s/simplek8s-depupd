package moby

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
)

func TestName(t *testing.T) {
	d := DependencyMoby{}

	want := "moby"
	got := d.Name()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"rootfs-overlay/usr/share/factory/usr/local/bin/check-config.sh"}
	d := DependencyMoby{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchLatestVersion(t *testing.T) {
	d := DependencyMoby{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	if !dependency.RegExpVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, dependency.RegExpVersion)
	}
}

var testCurrentVersion = "1.3.0-rc.1"

var testFileCurrentVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_TAG="docker-v` + testCurrentVersion + `"
EXPECTED_SHA256="0000000000000000000000000000000000000000000000000000000000000001"
INSTALL_URL="https://raw.githubusercontent.com/moby/moby/${INSTALL_TAG}/contrib/check-config.sh"
`)

func TestFetchCommittedVersion(t *testing.T) {
	d := DependencyMoby{}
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

var testNewVersion = "2.3.4"

var testFileNewVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_TAG="docker-v` + testNewVersion + `"
EXPECTED_SHA256="0000000000000000000000000000000000000000000000000000000000000001"
INSTALL_URL="https://raw.githubusercontent.com/moby/moby/${INSTALL_TAG}/contrib/check-config.sh"
`)

func TestSetVersion(t *testing.T) {
	d := DependencyMoby{}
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
	d := DependencyMoby{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	checksums, err := d.FetchLatestChecksums(dependency.Params{}, version)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := checksums[dependency.ChecksumLabelTopLevel]
	if !ok {
		t.Fatalf("no checksum for the top level label: %v", checksums)
	}
	if !dependency.RegExpSha256.MatchString(got) {
		t.Fatalf("top level label is not a sha256: %q", got)
	}
}

func TestGetCommitMessageFormat(t *testing.T) {
	d := DependencyMoby{}
	want := "rootfs: upgrade moby to %s"
	got := d.GetCommitMessageFormat()
	if got != want {
		t.Errorf("unexpected value, want %q, got %q", want, got)
	}
}
