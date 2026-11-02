package kubectl

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
)

func TestName(t *testing.T) {
	d := DependencyKubectl{}

	want := "k8s"
	got := d.Name()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"rootfs-overlay/usr/share/factory/usr/local/bin/kubectl"}
	d := DependencyKubectl{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchLatestVersion(t *testing.T) {
	d := DependencyKubectl{}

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

INSTALL_VERSION="` + testCurrentVersion + `"
INSTALL_PLATFORM="linux"
`)

func TestFetchCommittedVersion(t *testing.T) {
	d := DependencyKubectl{}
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

INSTALL_VERSION="` + testNewVersion + `"
INSTALL_PLATFORM="linux"
`)

func TestSetVersion(t *testing.T) {
	d := DependencyKubectl{}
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
	d := DependencyKubectl{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	checksums, err := d.FetchLatestChecksums(dependency.Params{}, version)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"kubectl-x86_64",
		"kubectl-aarch64",
		"kubeadm-x86_64",
		"kubeadm-aarch64",
		"kubelet-x86_64",
		"kubelet-aarch64",
	}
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
	d := DependencyKubectl{}
	want := "rootfs: upgrade k8s to %s"
	got := d.GetCommitMessageFormat()
	if got != want {
		t.Errorf("unexpected value, want %q, got %q", want, got)
	}
}
