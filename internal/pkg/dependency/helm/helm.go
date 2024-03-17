package helm

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyHelm struct {
	dependency.Dependency
}

const Name string = "helm"

func (d *DependencyHelm) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^INSTALL_VERSION="(?P<version>\d+\.\d+\.\d+)"$`)

func (d *DependencyHelm) FetchCommitedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommitedVersionByRegexp(params, d.Files(), rVersion)
}

func (d *DependencyHelm) FetchLatestVersion(params dependency.Params) (string, error) {
	version, err := github.FetchLatestTagName("helm/helm", &params.GithubToken)
	common.CheckIfError(err)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return version, nil
}

func (d *DependencyHelm) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, rVersion, fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version))
}

func (d *DependencyHelm) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/helm"}
}

func (d *DependencyHelm) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyHelm) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch commited dependency version
	currentVersions, err := d.FetchCommitedVersion(params)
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
