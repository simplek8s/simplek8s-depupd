package containerd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
)

func TestName(t *testing.T) {
	d := DependencyContainerd{}

	want := "containerd"
	got := d.Name()

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/containerd"}
	d := DependencyContainerd{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchLatestVersion(t *testing.T) {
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

var testCurrentVersion = "1.7.0"

var testFileContainerdCurrentVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_CONTAINERD_VERSION="` + testCurrentVersion + `"
INSTALL_CONTAINERD_PLATFORM="linux"
`)

func TestFetchCommitedVersion(t *testing.T) {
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

var testNewVersion = "2.3.4"

var testFileContainerdNewVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_CONTAINERD_VERSION="` + testNewVersion + `"
INSTALL_CONTAINERD_PLATFORM="linux"
`)

func TestSetVersion(t *testing.T) {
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
