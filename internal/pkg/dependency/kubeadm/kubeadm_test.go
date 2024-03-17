package kubeadm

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
	d := DependencyKubeadm{}

	want := "k8s"
	got := d.Name()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/kubeadm"}
	d := DependencyKubeadm{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchLatestVersion(t *testing.T) {
	d := DependencyKubeadm{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	rVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}

var testCurrentVersion = "1.26.2"

var testFileCurrentVersion = []byte(`#!/usr/bin/env sh
set -e

INSTALL_VERSION="` + testCurrentVersion + `"
INSTALL_PLATFORM="linux"
`)

func TestFetchCommitedVersion(t *testing.T) {
	d := DependencyKubeadm{}
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		d.Files()[0]: testFileCurrentVersion,
	})

	versions, err := d.FetchCommitedVersion(dependency.Params{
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

INSTALL_VERSION="` + testNewVersion + `"
INSTALL_PLATFORM="linux"
`)

func TestSetVersion(t *testing.T) {
	d := DependencyKubeadm{}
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

func TestGetCommitMessageFormat(t *testing.T) {
	d := DependencyKubeadm{}
	want := "rootfs: upgrade k8s to %s"
	got := d.GetCommitMessageFormat()
	if got != want {
		t.Errorf("unexpected value, want %q, got %q", want, got)
	}
}
