package dependency

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestKubecmdFetchLatestVersion(t *testing.T) {
	dk := DependencyKubecmd{}

	version, err := dk.FetchLatestVersion()
	if err != nil {
		t.Fatal(err)
	}

	rVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}

var testFileKubecmdCurrentVersion = `#!/usr/bin/env sh
set -e

INSTALL_KUBERNETES_VERSION="1.26.2"
INSTALL_KUBERNETES_PLATFORM="linux"
`

var testFileKubecmdNewVersion = `#!/usr/bin/env sh
set -e

INSTALL_KUBERNETES_VERSION="2.3.4"
INSTALL_KUBERNETES_PLATFORM="linux"
`

func prepareWorkdir(t *testing.T, relativeFilename string) (workdir string) {
	workdir = t.TempDir()
	filename := filepath.Join(workdir, relativeFilename)
	path := filepath.Dir(filename)

	err := os.MkdirAll(path, 0755)
	if err != nil {
		t.Error(err)
	}

	err = os.WriteFile(filename, []byte(testFileKubecmdCurrentVersion), 0644)
	if err != nil {
		t.Error(err)
	}

	return workdir
}

func TestKubecmdFetchCommitedVersion(t *testing.T) {
	d := DependencyKubecmd{}
	workdir := prepareWorkdir(t, d.Files()[0])

	version, err := d.FetchCommitedVersion(workdir)
	if err != nil {
		t.Error(err)
	}
	t.Log(version)
}

func TestKubecmdSetVersion(t *testing.T) {
	d := DependencyKubecmd{}
	workdir := prepareWorkdir(t, d.Files()[0])
	newVersion := "2.3.4"

	if err := d.SetVersion(workdir, newVersion); err != nil {
		t.Error(err)
	}
	c, err := os.ReadFile(filepath.Join(workdir, d.Files()[0]))
	if err != nil {
		t.Error(err)
	}
	if string(c) != testFileKubecmdNewVersion {
		t.Errorf("unexpected value, want %q, got %q", testFileKubecmdNewVersion, string(c))
	}
}
