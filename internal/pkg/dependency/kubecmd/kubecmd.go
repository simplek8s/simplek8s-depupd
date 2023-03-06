package kubecmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
)

type DependencyKubecmd struct {
	dependency.Dependency
}

func (d *DependencyKubecmd) Name() string {
	return "kubernetes"
}

var rVersion = regexp.MustCompile(`^INSTALL_KUBERNETES_VERSION="(?P<version>\d+\.\d+\.\d+)"$`)

func (d *DependencyKubecmd) FetchCommitedVersion(workdir string) (string, error) {
	filename := filepath.Join(workdir, d.Files()[0])
	file, err := os.OpenFile(filename, os.O_RDONLY, 0644)
	common.CheckIfError(err)
	defer file.Close()

	s := bufio.NewScanner(file)
	for s.Scan() {
		line := s.Text()
		match := rVersion.FindStringSubmatch(line)
		if len(match) != len(rVersion.SubexpNames()) {
			continue
		}
		return match[rVersion.SubexpIndex("version")], nil
	}
	return "", fmt.Errorf("can not find version from %s using regexp %s", filename, rVersion)
}

type ReleaseMonitorinResponse struct {
	LatestVersion  string   `json:"latest_version"`
	Versions       []string `json:"versions"`
	StableVersions []string `json:"stable_versions"`
}

func (d *DependencyKubecmd) FetchLatestVersion() (string, error) {
	projectID := 10954
	url := fmt.Sprintf("https://release-monitoring.org/api/v2/versions/?project_id=%d", projectID)
	resp, err := http.Get(url)
	common.CheckIfError(err)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code, %d", resp.StatusCode)
	}

	respJson := &ReleaseMonitorinResponse{}
	err = json.NewDecoder(resp.Body).Decode(respJson)
	common.CheckIfError(err)

	if len(respJson.StableVersions) == 0 {
		return "", fmt.Errorf("can not find stable version")
	}

	return respJson.StableVersions[0], nil
}

func (d *DependencyKubecmd) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	var content string
	func() {
		file, err := os.OpenFile(filename, os.O_RDONLY, 0644)
		common.CheckIfError(err)
		defer file.Close()

		s := bufio.NewScanner(file)
		for s.Scan() {
			line := s.Text()
			if rVersion.MatchString(line) {
				content += fmt.Sprintf("INSTALL_KUBERNETES_VERSION=\"%s\"\n", version)
			} else {
				content += line + "\n"
			}
		}
	}()
	return os.WriteFile(filename, []byte(content), 0644)
}

func (d *DependencyKubecmd) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/kubecmd"}
}
