package k9s

import (
	"fmt"
	"path/filepath"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyK9s struct {
	dependency.Dependency
}

const Name string = "k9s"
const githubRepository string = "derailed/k9s"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/k9s",
}

func (d *DependencyK9s) Name() string {
	return Name
}

func (d *DependencyK9s) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyK9s) FetchLatestVersion(params dependency.Params) (string, error) {
	return github.FetchLatestTagNameWithoutVersionPrefix(githubRepository, &params.GithubToken)
}

func (d *DependencyK9s) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

// FetchLatestChecksums resolves the sha256 of both architecture tarballs from
// the release checksums file.
func (d *DependencyK9s) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	url := "https://github.com/derailed/k9s/releases/download/v" + version + "/checksums.sha256"
	return dependency.FetchChecksums([]dependency.ChecksumTarget{
		{Label: "x86_64", URL: url, Asset: "k9s_Linux_amd64.tar.gz"},
		{Label: "aarch64", URL: url, Asset: "k9s_Linux_arm64.tar.gz"},
	})
}

func (d *DependencyK9s) Files() []string {
	return files
}

func (d *DependencyK9s) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyK9s) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
