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

func TestKubecmdFetchCommitedVersion(t *testing.T) {
	dir := t.TempDir()
	d := DependencyKubecmd{}

	filename := filepath.Join(dir, d.Files()[0])
	path := filepath.Dir(filename)

	err := os.MkdirAll(path, 0755)
	if err != nil {
		t.Error(err)
	}

	content := `#!/usr/bin/env sh
set -e

INSTALL_KUBERNETES_VERSION="1.26.2"
INSTALL_KUBERNETES_PLATFORM="linux"
`

	err = os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		t.Error(err)
	}

	version, err := d.FetchCommitedVersion(dir)
	if err != nil {
		t.Error(err)
	}

	t.Log(version)
}
