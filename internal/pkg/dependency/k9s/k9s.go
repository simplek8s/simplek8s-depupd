package k9s

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyK9s struct {
	dependency.Dependency
}

const Name string = "k9s"

func (d *DependencyK9s) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^INSTALL_VERSION="(?P<version>\d+\.\d+\.\d+)"$`)

func (d *DependencyK9s) FetchCommitedVersion(workdir string) (string, error) {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.FetchVersionFromFilenameByRegexp(filename, rVersion)
}

func (d *DependencyK9s) FetchLatestVersion(params dependency.ParamsFetchLatestVersion) (string, error) {
	version, err := github.FetchGithubLatestTagName("derailed/k9s", &params.GithubToken)
	common.CheckIfError(err)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return version, nil
}

func (d *DependencyK9s) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, rVersion, fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version))
}

func (d *DependencyK9s) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/k9s"}
}

func (d *DependencyK9s) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}
