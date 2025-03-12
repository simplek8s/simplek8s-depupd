package linuxx8664

import (
	"bufio"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
)

type DependencyLinux struct {
	dependency.Dependency
}

const Name string = "linux-x86_64"

var files []string = []string{
	"configs/simplek8s_pc_x86_64_efi_bios.defconfig",
}

func (d *DependencyLinux) Name() string {
	return Name
}

var RegExpInstallVersion = regexp.MustCompile(`^BR2_LINUX_KERNEL_CUSTOM_VERSION_VALUE="` + dependency.RegExpVersionPattern + `"$`)

func (d *DependencyLinux) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), RegExpInstallVersion)
}

var rs = map[string]*regexp.Regexp{
	"major": regexp.MustCompile(`^VERSION = (?P<major>\d+)$`),
	"minor": regexp.MustCompile(`^PATCHLEVEL = (?P<minor>\d+)$`),
	"patch": regexp.MustCompile(`^SUBLEVEL = (?P<patch>\d+)$`),
	"extra": regexp.MustCompile(`^EXTRAVERSION = (?P<extra>[\-\+][\.\w]+)$`),
}

func (d *DependencyLinux) FetchLatestVersion(_ dependency.Params) (version string, err error) {
	vs := map[string]string{
		"major": "",
		"minor": "",
		"patch": "",
		"extra": "",
	}
	tag := "linux-6.12.y"
	url := fmt.Sprintf("https://git.kernel.org/pub/scm/linux/kernel/git/stable/linux.git/plain/Makefile?h=%s", tag)

	var resp *http.Response
	resp, err = http.Get(url)
	common.CheckIfError(err)
	defer resp.Body.Close()

	s := bufio.NewScanner(resp.Body)
	for s.Scan() {
		line := s.Text()

		for k, r := range rs {
			m := r.FindStringSubmatch(line)
			if len(m) == len(r.SubexpNames()) {
				vs[k] = m[r.SubexpIndex(k)]
			}
		}

		if vs["major"] != "" && vs["minor"] != "" && vs["patch"] != "" && vs["extra"] != "" {
			break
		}
	}

	version = fmt.Sprintf("%s.%s.%s%s", vs["major"], vs["minor"], vs["patch"], vs["extra"])
	return
}

func (d *DependencyLinux) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, RegExpInstallVersion, fmt.Sprintf("BR2_LINUX_KERNEL_CUSTOM_VERSION_VALUE=\"%s\"\n", version))
}

func (d *DependencyLinux) Files() []string {
	return files
}

func (d *DependencyLinux) GetCommitMessageFormat() string {
	return "linux: upgrade " + Name + " to %s"
}

func (d *DependencyLinux) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch committed dependency version
	currentVersions, err := d.FetchCommittedVersion(params)
	common.CheckIfError(err)

	// Fetch latest online dependency version
	newVersion, err = d.FetchLatestVersion(params)
	common.CheckIfError(err)

	for _, currentVersion := range currentVersions {
		updateAvailable = dependency.CompareVersions(currentVersion, newVersion)
		if updateAvailable {
			return true, currentVersion, newVersion, nil
		}
	}
	return false, newVersion, newVersion, nil
}
