package cni

import (
	"fmt"
	"path/filepath"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyCni struct {
	dependency.Dependency
}

const Name string = "cni"
const githubRepository string = "containernetworking/plugins"

func (d *DependencyCni) Name() string {
	return Name
}

func (d *DependencyCni) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyCni) FetchLatestVersion(params dependency.Params) (string, error) {
	version, err := github.FetchLatestTagName(githubRepository, &params.GithubToken)
	common.CheckIfError(err)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return version, nil
}

func (d *DependencyCni) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

func (d *DependencyCni) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/opt/cni/bin/bridge"}
}

func (d *DependencyCni) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyCni) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
