package containerd

import (
	"fmt"
	"path/filepath"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyContainerd struct {
	dependency.Dependency
}

const Name string = "containerd"
const githubRepository string = "containerd/containerd"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/containerd",
}

func (d *DependencyContainerd) Name() string {
	return Name
}

func (d *DependencyContainerd) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyContainerd) FetchLatestVersion(params dependency.Params) (string, error) {
	return github.FetchLatestTagNameWithoutVersionPrefix(githubRepository, &params.GithubToken)
}

func (d *DependencyContainerd) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

// FetchLatestChecksums resolves the sha256 of both architecture bundles, which
// the release publishes next to each one.
func (d *DependencyContainerd) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	var targets []dependency.ChecksumTarget
	for _, arch := range []struct{ label, arch string }{
		{label: "x86_64", arch: "amd64"},
		{label: "aarch64", arch: "arm64"},
	} {
		asset := fmt.Sprintf("containerd-static-%s-linux-%s.tar.gz", version, arch.arch)
		targets = append(targets, dependency.ChecksumTarget{
			Label: arch.label,
			URL:   "https://github.com/containerd/containerd/releases/download/v" + version + "/" + asset + ".sha256sum",
			Asset: asset,
		})
	}
	return dependency.FetchChecksums(targets)
}

func (d *DependencyContainerd) Files() []string {
	return files
}

func (d *DependencyContainerd) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyContainerd) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
