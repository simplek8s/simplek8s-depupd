package containerd

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
)

func TestContainerdName(t *testing.T) {
	d := DependencyContainerd{}

	want := "containerd"
	got := d.Name()

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

var testCurrentVersion = "1.7.0"

var testFileContainerdCurrentVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_CONTAINERD_VERSION="` + testCurrentVersion + `"
INSTALL_CONTAINERD_PLATFORM="linux"
`)

var testNewVersion = "2.3.4"

var testFileContainerdNewVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_CONTAINERD_VERSION="` + testNewVersion + `"
INSTALL_CONTAINERD_PLATFORM="linux"
`)

func TestContainerdFetchCommitedVersion(t *testing.T) {
	d := DependencyContainerd{}
	workdir := dependency.TestPrepareWorkdir(t, d.Files()[0], testFileContainerdCurrentVersion)

	version, err := d.FetchCommitedVersion(workdir)
	if err != nil {
		t.Fatal(err)
	}
	if version != testCurrentVersion {
		t.Fatalf("got %q, want %q", version, testCurrentVersion)
	}
}

func TestContainerdFetchLatestVersion(t *testing.T) {
	d := DependencyContainerd{}

	version, err := d.FetchLatestVersion()
	if err != nil {
		t.Fatal(err)
	}

	rVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}

func TestContainerdSetVersion(t *testing.T) {
	d := DependencyContainerd{}
	workdir := dependency.TestPrepareWorkdir(t, d.Files()[0], testFileContainerdCurrentVersion)

	if err := d.SetVersion(workdir, testNewVersion); err != nil {
		t.Error(err)
	}
	c, err := os.ReadFile(filepath.Join(workdir, d.Files()[0]))
	if err != nil {
		t.Error(err)
	}
	if !bytes.Equal(c, testFileContainerdNewVersion) {
		t.Errorf("unexpected value, want %q, got %q", testFileContainerdNewVersion, string(c))
	}
}
