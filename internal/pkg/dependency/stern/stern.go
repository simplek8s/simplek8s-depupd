package stern

import (
	"fmt"
	"path/filepath"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyStern struct {
	dependency.Dependency
}

const Name string = "stern"
const githubRepository string = "stern/stern"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/stern",
}

func (d *DependencyStern) Name() string {
	return Name
}

func (d *DependencyStern) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyStern) FetchLatestVersion(params dependency.Params) (string, error) {
	return github.FetchLatestTagNameWithoutVersionPrefix(githubRepository, &params.GithubToken)
}

func (d *DependencyStern) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

// FetchLatestChecksums resolves the sha256 of both architecture tarballs from
// the release checksums file.
func (d *DependencyStern) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	url := "https://github.com/stern/stern/releases/download/v" + version + "/checksums.txt"
	return dependency.FetchChecksums([]dependency.ChecksumTarget{
		{Label: "x86_64", URL: url, Asset: fmt.Sprintf("stern_%s_linux_amd64.tar.gz", version)},
		{Label: "aarch64", URL: url, Asset: fmt.Sprintf("stern_%s_linux_arm64.tar.gz", version)},
	})
}

func (d *DependencyStern) Files() []string {
	return files
}

func (d *DependencyStern) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyStern) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
