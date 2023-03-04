package dependency

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
)

type DependencyKubecmd struct {
	Dependency
}

func (d *DependencyKubecmd) Name() string {
	return "kubernetes"
}

func (d *DependencyKubecmd) FetchCommitedVersion(workdir string) (string, error) {
	panic("not implemented") // TODO: Implement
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
	panic("not implemented") // TODO: Implement
}

func (d *DependencyKubecmd) Files() []string {
	return []string{"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/kubecmd"}
}
