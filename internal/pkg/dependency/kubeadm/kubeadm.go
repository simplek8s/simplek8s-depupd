package kubeadm

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
)

type DependencyKubeadm struct {
	dependency.Dependency
}

const Name string = "k8s"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/sysroot/usr/share/factory/usr/local/bin/kubeadm",
}

func (d *DependencyKubeadm) Name() string {
	return Name
}

var rVersion = regexp.MustCompile(`^INSTALL_VERSION="(?P<version>\d+\.\d+\.\d+)"$`)

func (d *DependencyKubeadm) FetchCommitedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommitedVersionByRegexp(params, d.Files(), rVersion)
}

func (d *DependencyKubeadm) FetchLatestVersion(params dependency.Params) (version string, err error) {
	url := "https://storage.googleapis.com/kubernetes-release/release/stable.txt"
	resp, err := http.Get(url)
	common.CheckIfError(err)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code, %d", resp.StatusCode)
	}

	vBytes, err := io.ReadAll(resp.Body)
	common.CheckIfError(err)

	version = string(vBytes)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return
}

func (d *DependencyKubeadm) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(filename, rVersion, fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version))
}

func (d *DependencyKubeadm) Files() []string {
	return files
}

func (d *DependencyKubeadm) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyKubeadm) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
	// Fetch commited dependency version
	currentVersions, err := d.FetchCommitedVersion(params)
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
