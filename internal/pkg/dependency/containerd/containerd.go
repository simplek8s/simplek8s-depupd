package containerd

import (
	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyContainerd struct {
	dependency.Dependency
}

func (d *DependencyContainerd) Name() string {
	return "containerd"
}

func (d *DependencyContainerd) FetchCommitedVersion(workdir string) (string, error) {
	panic("unimplemented")
}

func (d *DependencyContainerd) FetchLatestVersion() (string, error) {
	return github.FetchGithubLatestTagName("containerd/containerd")
}

func (d *DependencyContainerd) SetVersion(workdir string, version string) error {
	panic("unimplemented")
}

func (d *DependencyContainerd) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/containerd"}
}
