package linuxrpi4

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyLinux struct {
	dependency.Dependency
}

const Name string = "linux-rpi4"

func (d *DependencyLinux) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION="\$\(call github,raspberrypi,linux,(?P<version>[\w-.]+)\)/linux-[\w-.]+.tar.gz"$`)

func (d *DependencyLinux) FetchCommitedVersion(params dependency.Params) (string, error) {
	filename := filepath.Join(params.Workdir, d.Files()[0])
	hash, err := dependency.FetchVersionFromFilenameByRegexp(filename, rVersion)
	common.CheckIfError(err)

	return hash, nil
}

func (d *DependencyLinux) FetchLatestVersion(p dependency.Params) (version string, err error) {
	project := "raspberrypi/linux"
	branch := "rpi-6.1.y"

	hash, err := github.FetchHash(project, "heads/"+branch, &p.GithubToken)
	common.CheckIfError(err)

	return hash, nil
}

func (d *DependencyLinux) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	newLine := fmt.Sprintf("BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION=\"$(call github,raspberrypi,linux,%s)/linux-%s.tar.gz\"\n", version, version)
	return dependency.SetVersionForFilename(filename, rVersion, newLine)
}

func (d *DependencyLinux) Files() []string {
	return []string{"configs/simplek8s_raspberrypi4_64_defconfig"}
}

func (d *DependencyLinux) GetCommitMessageFormat() string {
	return "linux: upgrade " + Name + " to %s"
}

func (d *DependencyLinux) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch commited dependency version
	currentVersion, err = d.FetchCommitedVersion(params)
	common.CheckIfError(err)

	// Fetch latest online dependency version
	newVersion, err = d.FetchLatestVersion(params)
	common.CheckIfError(err)

	updateAvailable = currentVersion != newVersion
	return
}
