package kubectx

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyKubectx struct {
	dependency.Dependency
}

const Name string = "kubectx"

func (d *DependencyKubectx) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^INSTALL_VERSION="(?P<version>\d+\.\d+\.\d+)"$`)

func (d *DependencyKubectx) FetchCommitedVersion(workdir string) (string, error) {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.FetchVersionFromFilenameByRegexp(filename, rVersion)
}

func (d *DependencyKubectx) FetchLatestVersion(params dependency.ParamsFetchLatestVersion) (string, error) {
	version, err := github.FetchGithubLatestTagName("ahmetb/kubectx", &params.GithubToken)
	common.CheckIfError(err)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return version, nil
}

func (d *DependencyKubectx) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, rVersion, fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version))
}

func (d *DependencyKubectx) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/kubectx"}
}

func (d *DependencyKubectx) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}
