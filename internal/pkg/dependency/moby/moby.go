package moby

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
	"github.com/simplek8s/simplek8s-depupd/pkg/github"
)

type DependencyMoby struct {
	dependency.Dependency
}

const Name string = "moby"
const githubRepository string = "moby/moby"

// moby tags its engine releases as docker-vX.Y.Z.
const tagPrefix string = "docker-v"

const checkConfigFile string = "contrib/check-config.sh"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/check-config.sh",
}

// The wrapper pins the script to a release tag instead of the drifting master
// branch, so this dependency follows that tag.
var rInstallTag = regexp.MustCompile(`^INSTALL_TAG="` + tagPrefix + `(?P<version>\d+\.\d+\.\d+(?:-([\.\w]+))?)"$`)

func (d *DependencyMoby) Name() string {
	return Name
}

func (d *DependencyMoby) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), rInstallTag)
}

func (d *DependencyMoby) FetchLatestVersion(params dependency.Params) (string, error) {
	tagName, err := github.FetchLatestTagName(githubRepository, &params.GithubToken)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(tagName, tagPrefix) {
		return "", fmt.Errorf("unexpected tag %q, want one prefixed by %q", tagName, tagPrefix)
	}
	return strings.TrimPrefix(tagName, tagPrefix), nil
}

func (d *DependencyMoby) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		rInstallTag,
		fmt.Sprintf("INSTALL_TAG=\"%s%s\"\n", tagPrefix, version),
	)
}

// FetchLatestChecksums hashes the pinned script itself: moby publishes no
// checksum file for contrib/check-config.sh.
func (d *DependencyMoby) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	return dependency.FetchChecksums([]dependency.ChecksumTarget{
		{
			Label: dependency.ChecksumLabelTopLevel,
			URL:   fmt.Sprintf("https://raw.githubusercontent.com/%s/%s%s/%s", githubRepository, tagPrefix, version, checkConfigFile),
			Hash:  true,
		},
	})
}

func (d *DependencyMoby) Files() []string {
	return files
}

func (d *DependencyMoby) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyMoby) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
