package linuxrpi4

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

func (d *DependencyLinux) FetchLatestVersion(params dependency.Params) (version string, err error) {
	project := "raspberrypi/linux"
	branch := "rpi-6.1.y"

	hash, err := github.FetchHash(project, "heads/"+branch, &params.GithubToken)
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

// Only compare kernel versions from hashes, in order to
// reduce pull requests.
func (d *DependencyLinux) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentHash string, newHash string, err error) {
	// Fetch commited dependency version
	currentHash, err = d.FetchCommitedVersion(params)
	common.CheckIfError(err)
	currentVersion := GetKernelVersionFromHash(currentHash, &params.GithubToken)

	// Fetch latest online dependency version
	newHash, err = d.FetchLatestVersion(params)
	common.CheckIfError(err)
	newVersion := GetKernelVersionFromHash(newHash, &params.GithubToken)

	updateAvailable = dependency.CompareVersions(currentVersion, newVersion)
	return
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
