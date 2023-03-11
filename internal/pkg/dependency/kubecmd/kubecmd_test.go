package kubecmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
)

func TestKubecmdName(t *testing.T) {
	d := DependencyKubecmd{}

	want := "k8s"
	got := d.Name()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/kubecmd"}
	d := DependencyKubecmd{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKubecmdFetchLatestVersion(t *testing.T) {
	d := DependencyKubecmd{}

	version, err := d.FetchLatestVersion()
	if err != nil {
		t.Fatal(err)
	}

	rVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}

var testCurrentVersion = "1.26.2"

var testFileKubecmdCurrentVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_KUBERNETES_VERSION="` + testCurrentVersion + `"
INSTALL_KUBERNETES_PLATFORM="linux"
`)

var testNewVersion = "2.3.4"

var testFileKubecmdNewVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_KUBERNETES_VERSION="` + testNewVersion + `"
INSTALL_KUBERNETES_PLATFORM="linux"
`)

func TestKubecmdFetchCommitedVersion(t *testing.T) {
	d := DependencyKubecmd{}
	workdir := dependency.TestPrepareWorkdir(t, d.Files()[0], testFileKubecmdCurrentVersion)

	version, err := d.FetchCommitedVersion(workdir)
	if err != nil {
		t.Fatal(err)
	}
	if version != testCurrentVersion {
		t.Fatalf("got %q, want %q", version, testCurrentVersion)
	}
}

func TestKubecmdSetVersion(t *testing.T) {
	d := DependencyKubecmd{}
	workdir := dependency.TestPrepareWorkdir(t, d.Files()[0], testFileKubecmdCurrentVersion)

	if err := d.SetVersion(workdir, testNewVersion); err != nil {
		t.Error(err)
	}
	c, err := os.ReadFile(filepath.Join(workdir, d.Files()[0]))
	if err != nil {
		t.Error(err)
	}
	if !bytes.Equal(c, testFileKubecmdNewVersion) {
		t.Errorf("unexpected value, want %q, got %q", testFileKubecmdNewVersion, string(c))
	}
}
