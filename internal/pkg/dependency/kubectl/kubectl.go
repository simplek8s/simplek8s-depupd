package kubectl

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/dependency"
)

type DependencyKubectl struct {
	dependency.Dependency
}

const Name string = "k8s"

var files []string = []string{
	"rootfs-overlay/usr/share/factory/usr/local/bin/kubectl",
}

func (d *DependencyKubectl) Name() string {
	return Name
}

func (d *DependencyKubectl) FetchCommittedVersion(params dependency.Params) (map[string]string, error) {
	return dependency.FetchCommittedVersionByRegexp(params, d.Files(), dependency.RegExpInstallVersion)
}

func (d *DependencyKubectl) FetchLatestVersion(params dependency.Params) (version string, err error) {
	url := "https://dl.k8s.io/release/stable.txt"
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code, %d", resp.StatusCode)
	}

	vBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	version = string(vBytes)
	if string(version[0]) == "v" {
		version = version[1:]
	}
	return
}

func (d *DependencyKubectl) SetVersion(workdir string, version string) error {
	filename := filepath.Join(workdir, d.Files()[0])
	return dependency.SetVersionForFilename(
		filename,
		dependency.RegExpInstallVersion,
		fmt.Sprintf("INSTALL_VERSION=\"%s\"\n", version),
	)
}

// FetchLatestChecksums resolves the sha256 of the k8s release binaries. A
// single wrapper serves kubectl, kubeadm and kubelet, and dl.k8s.io publishes
// a bare hash next to each binary.
func (d *DependencyKubectl) FetchLatestChecksums(params dependency.Params, version string) (map[string]string, error) {
	binaries := []struct {
		name  string
		label string
		arch  string
	}{
		{name: "kubectl", label: "kubectl-x86_64", arch: "amd64"},
		{name: "kubectl", label: "kubectl-aarch64", arch: "arm64"},
		{name: "kubeadm", label: "kubeadm-x86_64", arch: "amd64"},
		{name: "kubeadm", label: "kubeadm-aarch64", arch: "arm64"},
		{name: "kubelet", label: "kubelet-x86_64", arch: "amd64"},
		{name: "kubelet", label: "kubelet-aarch64", arch: "arm64"},
	}

	targets := make([]dependency.ChecksumTarget, 0, len(binaries))
	for _, binary := range binaries {
		targets = append(targets, dependency.ChecksumTarget{
			Label: binary.label,
			URL: fmt.Sprintf(
				"https://dl.k8s.io/release/v%s/bin/linux/%s/%s.sha256",
				version,
				binary.arch,
				binary.name,
			),
		})
	}

	return dependency.FetchChecksums(targets)
}

func (d *DependencyKubectl) Files() []string {
	return files
}

func (d *DependencyKubectl) GetCommitMessageFormat() string {
	return "rootfs: upgrade " + Name + " to %s"
}

func (d *DependencyKubectl) IsUpdateAvailable(params dependency.Params) (updateAvailable bool, currentVersion string, newVersion string, err error) {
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
