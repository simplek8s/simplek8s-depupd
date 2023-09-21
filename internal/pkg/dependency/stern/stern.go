package stern

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyStern struct {
	dependency.Dependency
}

const Name string = "stern"

func (d *DependencyStern) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^INSTALL_VERSION="(?P<version>\d+\.\d+\.\d+)"$`)

func (d *DependencyStern) FetchCommitedVersion(params dependency.Params) (string, error) {
	filename := filepath.Join(params.Workdir, d.Files()[0])
	return dependency.FetchVersionFromFilenameByRegexp(filename, rVersion)
}

func (d *DependencyStern) FetchLatestVersion(params dependency.Params) (string, error) {
	version, err := github.FetchLatestTagName("stern/stern", &params.GithubToken)
	common.CheckIfError(err)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return version, nil
}

func (d *DependencyStern) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, rVersion, fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version))
}

func (d *DependencyStern) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/stern"}
}

func (d *DependencyStern) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyStern) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch commited dependency version
	currentVersion, err = d.FetchCommitedVersion(params)
	common.CheckIfError(err)

	// Fetch latest online dependency version
	newVersion, err = d.FetchLatestVersion(params)
	common.CheckIfError(err)

	updateAvailable = dependency.CompareVersions(currentVersion, newVersion)
	return
}
