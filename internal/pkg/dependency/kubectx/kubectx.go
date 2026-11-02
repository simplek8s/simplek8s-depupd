package kubectx

import (
	"fmt"
	"path/filepath"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyKubectx struct {
	dependency.Dependency
}

const Name string = "kubectx"
const githubRepository string = "ahmetb/kubectx"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/kubectx",
}

func (d *DependencyKubectx) Name() string {
	return Name
}

func (d *DependencyKubectx) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyKubectx) FetchLatestVersion(params dependency.Params) (string, error) {
	return github.FetchLatestTagNameWithoutVersionPrefix(githubRepository, &params.GithubToken)
}

func (d *DependencyKubectx) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

// FetchLatestChecksums resolves the sha256 of the kubectx and kubens tarballs
// from the release checksums file.
func (d *DependencyKubectx) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	url := "https://github.com/ahmetb/kubectx/releases/download/v" + version + "/checksums.txt"
	var targets []dependency.ChecksumTarget
	for _, name := range []string{"kubectx", "kubens"} {
		for _, arch := range []struct{ label, arch string }{
			{label: "x86_64", arch: "x86_64"},
			{label: "aarch64", arch: "arm64"},
		} {
			targets = append(targets, dependency.ChecksumTarget{
				Label: name + "-" + arch.label,
				URL:   url,
				Asset: fmt.Sprintf("%s_v%s_linux_%s.tar.gz", name, version, arch.arch),
			})
		}
	}
	return dependency.FetchChecksums(targets)
}

func (d *DependencyKubectx) Files() []string {
	return files
}

func (d *DependencyKubectx) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyKubectx) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
