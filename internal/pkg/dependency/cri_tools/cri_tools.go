package cri_tools

import (
	"fmt"
	"path/filepath"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyCriTools struct {
	dependency.Dependency
}

const Name string = "cri-tools"
const githubRepository string = "kubernetes-sigs/cri-tools"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/crictl",
}

func (d *DependencyCriTools) Name() string {
	return Name
}

func (d *DependencyCriTools) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyCriTools) FetchLatestVersion(params dependency.Params) (string, error) {
	return github.FetchLatestTagNameWithoutVersionPrefix(githubRepository, &params.GithubToken)
}

func (d *DependencyCriTools) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

// FetchLatestChecksums resolves the sha256 of the crictl and critest tarballs,
// which the release publishes as a bare hash next to each one.
func (d *DependencyCriTools) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	var targets []dependency.ChecksumTarget
	for _, name := range []string{"crictl", "critest"} {
		for _, arch := range []struct{ label, arch string }{
			{label: "x86_64", arch: "amd64"},
			{label: "aarch64", arch: "arm64"},
		} {
			targets = append(targets, dependency.ChecksumTarget{
				Label: name + "-" + arch.label,
				URL:   fmt.Sprintf("https://github.com/kubernetes-sigs/cri-tools/releases/download/v%s/%s-v%s-linux-%s.tar.gz.sha256", version, name, version, arch.arch),
			})
		}
	}
	return dependency.FetchChecksums(targets)
}

func (d *DependencyCriTools) Files() []string {
	return files
}

func (d *DependencyCriTools) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyCriTools) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch committed dependency version
	currentVersions, err := d.FetchCommittedVersion(params)
	if err != nil {
		panic(err)
	}

	// Fetch latest online dependency version
	newVersion, err = d.FetchLatestVersion(params)
	if err != nil {
		panic(err)
	}

	for _, currentVersion := range currentVersions {
		updateAvailable = dependency.CompareVersions(currentVersion, newVersion)
		if updateAvailable {
			return true, currentVersion, newVersion, nil
		}
	}
	return false, newVersion, newVersion, nil
}
