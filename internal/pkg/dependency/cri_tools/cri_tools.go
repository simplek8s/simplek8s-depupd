package cri_tools

import (
	"fmt"
	"path/filepath"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyCriTools struct {
	dependency.Dependency
}

const Name string = "cri-tools"
const githubRepository string = "kubernetes-sigs/cri-tools"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/crictl",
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

func (d *DependencyCriTools) Files() []string {
	return files
}

func (d *DependencyCriTools) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyCriTools) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch committed dependency version
	currentVersions, err := d.FetchCommittedVersion(params)
	common.CheckIfError(err)

	// Fetch latest online dependency version
	newVersion, err = d.FetchLatestVersion(params)
	common.CheckIfError(err)

	for _, currentVersion := range currentVersions {
		updateAvailable = dependency.CompareVersions(currentVersion, newVersion)
		if updateAvailable {
			return true, currentVersion, newVersion, nil
		}
	}
	return false, newVersion, newVersion, nil
}
