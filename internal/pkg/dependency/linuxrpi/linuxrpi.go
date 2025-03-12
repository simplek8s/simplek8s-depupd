package linuxrpi

import (
	"bufio"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/jlsalvador/simplek8s-depupd/pkg/github"
)

type DependencyLinux struct {
	dependency.Dependency
}

const Name string = "linux-rpi"

var files []string = []string{
	"configs/simplek8s_raspberrypi4_64.defconfig",
	"configs/simplek8s_raspberrypi5.defconfig",
}

func (d *DependencyLinux) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION="\$\(call github,raspberrypi,linux,(?P<version>[\w-.]+)\)/linux-[\w-.]+.tar.gz"$`)

func (d *DependencyLinux) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), rVersion)
}

func (d *DependencyLinux) FetchLatestVersion(params dependency.Params) (version string, err error) {
	project := "raspberrypi/linux"
	branch := "rpi-6.12.y"

	hash, err := github.FetchHash(project, "heads/"+branch, &params.GithubToken)
	common.CheckIfError(err)

	return hash, nil
}

func (d *DependencyLinux) SetVersion(workdir string, version string) error {
	for _, file := range d.Files() {
		filename := filepath.Join(workdir, file)
		newLine := fmt.Sprintf("BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION=\"$(call github,raspberrypi,linux,%s)/linux-%s.tar.gz\"\n", version, version)
		if err := dependency.SetVersionForFilename(filename, rVersion, newLine); err != nil {
			return err
		}
	}
	return nil
}

func (d *DependencyLinux) Files() []string {
	return files
}

func (d *DependencyLinux) GetCommitMessageFormat() string {
	return "linux: upgrade " + Name + " to %s"
}

// Only compare kernel versions from hashes, in order to
// reduce pull requests.
func (d *DependencyLinux) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch committed dependency version
	currentHashes, err := d.FetchCommittedVersion(params)
	common.CheckIfError(err)

	// Fetch latest online dependency version
	newHash, err := d.FetchLatestVersion(params)
	common.CheckIfError(err)
	newVersion = GetKernelVersionFromHash(newHash, &params.GithubToken)

	for _, currentHash := range currentHashes {
		currentVersion := GetKernelVersionFromHash(currentHash, &params.GithubToken)
		updateAvailable = dependency.CompareVersions(currentVersion, newVersion)

		if updateAvailable {
			return true, currentHash, newHash, nil
		}
	}
	var currentHash string
	for _, hash := range currentHashes {
		currentHash = hash
	}
	return false, currentHash, currentHash, nil
}

var rs = map[string]*regexp.Regexp{
	"major": regexp.MustCompile(`^VERSION = (?P<major>\d+)$`),
	"minor": regexp.MustCompile(`^PATCHLEVEL = (?P<minor>\d+)$`),
	"patch": regexp.MustCompile(`^SUBLEVEL = (?P<patch>\d+)$`),
}

func GetKernelVersionFromHash(hash string, githubToken *string) string {
	vs := map[string]string{
		"major": "",
		"minor": "",
		"patch": "",
	}
	url := fmt.Sprintf("https://raw.githubusercontent.com/raspberrypi/linux/%s/Makefile", hash)

	request, err := http.NewRequest(http.MethodGet, url, nil)
	common.CheckIfError(err)

	if githubToken != nil && len(*githubToken) > 0 {
		request.Header.Add("Authorization", fmt.Sprintf("Bearer %s", *githubToken))
	}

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

		if vs["major"] != "" && vs["minor"] != "" && vs["patch"] != "" {
			break
		}
	}

	version := fmt.Sprintf("%s.%s.%s", vs["major"], vs["minor"], vs["patch"])
	return version
}
