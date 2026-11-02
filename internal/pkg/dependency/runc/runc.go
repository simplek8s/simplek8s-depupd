package runc

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyRunc struct {
	dependency.Dependency
}

const Name string = "runc"
const githubRepository string = "opencontainers/runc"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/sbin/runc",
}

func (d *DependencyRunc) Name() string {
	return Name
}

const versionPattern = `(?P<version>\d+\.\d+\.\d+(?:-([\.\w]+))?)`

var rVersion = regexp.MustCompile(`^` + versionPattern + `$`)
var rInstallVersion = regexp.MustCompile(`^INSTALL_VERSION="` + versionPattern + `"$`)

func (d *DependencyRunc) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), rInstallVersion)
}

func (d *DependencyRunc) FetchLatestVersion(params dependency.Params) (string, error) {
	return github.FetchLatestTagNameWithoutVersionPrefix(githubRepository, &params.GithubToken)
}

func (d *DependencyRunc) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, rInstallVersion, fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version))
}

// FetchLatestChecksums resolves the sha256 of both architecture binaries. The
// release ships a single signed runc.sha256sum covering every architecture.
func (d *DependencyRunc) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	url := "https://github.com/opencontainers/runc/releases/download/v" + version + "/runc.sha256sum"
	return dependency.FetchChecksums([]dependency.ChecksumTarget{
		{Label: "x86_64", URL: url, Asset: "runc.amd64"},
		{Label: "aarch64", URL: url, Asset: "runc.arm64"},
	})
}

func (d *DependencyRunc) Files() []string {
	return files
}

func (d *DependencyRunc) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyRunc) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
