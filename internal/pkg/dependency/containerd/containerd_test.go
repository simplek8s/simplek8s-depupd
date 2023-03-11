package containerd

import (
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

func TestKubecmdFetchLatestVersion(t *testing.T) {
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
