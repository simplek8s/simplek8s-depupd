package linuxrpi

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
)

var testCases = map[string]struct {
	currentVersion string
	currentContent []byte
}{
	"configs/simplek8s_raspberrypi4_64.defconfig": {
		currentVersion: "fad58933544bb2a7b7db92847c25c79a83171fa6",
		currentContent: []byte(`BR2_aarch64=y
BR2_cortex_a72=y
BR2_ARM_FPU_VFPV4=y
BR2_TOOLCHAIN_EXTERNAL=y
BR2_TOOLCHAIN_EXTERNAL_BOOTLIN=y
BR2_CCACHE=y
BR2_OPTIMIZE_3=y
BR2_ENABLE_LTO=y
BR2_PER_PACKAGE_DIRECTORIES=y
BR2_ROOTFS_SKELETON_CUSTOM=y
BR2_ROOTFS_SKELETON_CUSTOM_PATH="$(CONFIG_DIR)/rootfs-skeleton"
BR2_INIT_SYSTEMD=y
BR2_ROOTFS_DEVICE_TABLE="system/device_table.txt $(CONFIG_DIR)/device_table.txt"
BR2_ROOTFS_DEVICE_TABLE_SUPPORTS_EXTENDED_ATTRIBUTES=y
BR2_SYSTEM_DEFAULT_PATH="/usr/local/sbin:/usr/local/bin:/usr/bin:/usr/sbin:/bin:/sbin"
BR2_GENERATE_LOCALE="C"
BR2_ROOTFS_OVERLAY="$(CONFIG_DIR)/rootfs-overlay"
BR2_ROOTFS_POST_FAKEROOT_SCRIPT="$(CONFIG_DIR)/rootfs-post-fakeroot.sh"
BR2_ROOTFS_POST_IMAGE_SCRIPT="$(CONFIG_DIR)/rootfs-post-image.sh"
BR2_LINUX_KERNEL=y
BR2_LINUX_KERNEL_CUSTOM_TARBALL=y
BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION="$(call github,raspberrypi,linux,fad58933544bb2a7b7db92847c25c79a83171fa6)/linux-fad58933544bb2a7b7db92847c25c79a83171fa6.tar.gz"
BR2_LINUX_KERNEL_DEFCONFIG="bcm2711"
BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="$(CONFIG_DIR)/linux.defconfig"
BR2_LINUX_KERNEL_XZ=y
BR2_LINUX_KERNEL_DTS_SUPPORT=y
BR2_LINUX_KERNEL_DTB_IS_SELF_BUILT=y
BR2_LINUX_KERNEL_INTREE_DTS_NAME="broadcom/bcm2711-rpi-4-b"`),
	},
	"configs/simplek8s_raspberrypi5.defconfig": {
		currentVersion: "1fec5aa6ef7497ff57d5e52e126ab370811ec024",
		currentContent: []byte(`BR2_aarch64=y
BR2_cortex_a76_a55=y
BR2_ARM_FPU_VFPV4=y
BR2_TOOLCHAIN_EXTERNAL=y
BR2_TOOLCHAIN_EXTERNAL_BOOTLIN=y
BR2_CCACHE=y
BR2_OPTIMIZE_3=y
BR2_ENABLE_LTO=y
BR2_REPRODUCIBLE=y
BR2_PER_PACKAGE_DIRECTORIES=y
BR2_ROOTFS_SKELETON_CUSTOM=y
BR2_ROOTFS_SKELETON_CUSTOM_PATH="$(CONFIG_DIR)/rootfs-skeleton"
BR2_INIT_SYSTEMD=y
BR2_INIT_SYSTEMD_VAR_NONE=y
# BR2_INIT_SYSTEMD_POPULATE_TMPFILES is not set
BR2_ROOTFS_DEVICE_TABLE="system/device_table.txt $(CONFIG_DIR)/device_table.txt"
BR2_ROOTFS_DEVICE_TABLE_SUPPORTS_EXTENDED_ATTRIBUTES=y
BR2_SYSTEM_DEFAULT_PATH="/usr/local/sbin:/usr/local/bin:/usr/bin:/usr/sbin:/bin:/sbin"
BR2_GENERATE_LOCALE="C"
BR2_ROOTFS_OVERLAY="$(CONFIG_DIR)/rootfs-overlay"
BR2_ROOTFS_POST_FAKEROOT_SCRIPT="$(CONFIG_DIR)/rootfs-post-fakeroot.sh"
BR2_ROOTFS_POST_IMAGE_SCRIPT="$(CONFIG_DIR)/rootfs-post-image.sh"
BR2_LINUX_KERNEL=y
BR2_LINUX_KERNEL_CUSTOM_TARBALL=y
BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION="$(call github,raspberrypi,linux,1fec5aa6ef7497ff57d5e52e126ab370811ec024)/linux-1fec5aa6ef7497ff57d5e52e126ab370811ec024.tar.gz"
BR2_LINUX_KERNEL_DEFCONFIG="bcm2712"
BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="$(CONFIG_DIR)/linux.defconfig board/raspberrypi/linux-4k-page-size.fragment"
BR2_LINUX_KERNEL_XZ=y
BR2_LINUX_KERNEL_DTS_SUPPORT=y
BR2_LINUX_KERNEL_DTB_IS_SELF_BUILT=y
BR2_LINUX_KERNEL_INTREE_DTS_NAME="broadcom/bcm2712-rpi-5-b"`),
	},
}

func TestName(t *testing.T) {
	d := DependencyLinux{}

	want := "linux-rpi"
	got := d.Name()

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := make([]string, 0, len(testCases))
	for filename, _ := range testCases {
		want = append(want, filename)
	}
	sort.Strings(want)

	d := DependencyLinux{}
	got := d.Files()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFetchLatestVersion(t *testing.T) {
	d := DependencyLinux{}

	version, err := d.FetchLatestVersion(dependency.Params{})
	if err != nil {
		t.Fatal(err)
	}

	rVersion := regexp.MustCompile(`^[0-9a-zA-Z]{40}$`)
	if !rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}

func TestFetchCommitedVersion(t *testing.T) {
	files := map[string][]byte{}
	for filename, tc := range testCases {
		files[filename] = tc.currentContent
	}

	d := DependencyLinux{}
	workdir := dependency.TestPrepareWorkdir(t, files)

	commitedVersionForEachFile, err := d.FetchCommitedVersion(dependency.Params{
		Workdir: workdir,
	})

	for filename, version := range commitedVersionForEachFile {
		if err != nil {
			t.Fatal(err)
		}
		if version != testCases[filename].currentVersion {
			t.Fatalf("got %q, want %q", version, testCases[filename].currentVersion)
		}
	}
}

var testNewVersion = "2.3.4"

var testFileNewVersion = []byte(`BR2_aarch64=y
BR2_cortex_a72=y
BR2_ARM_FPU_VFPV4=y
BR2_TOOLCHAIN_EXTERNAL=y
BR2_TOOLCHAIN_EXTERNAL_BOOTLIN=y
BR2_CCACHE=y
BR2_OPTIMIZE_3=y
BR2_ENABLE_LTO=y
BR2_PER_PACKAGE_DIRECTORIES=y
BR2_ROOTFS_SKELETON_CUSTOM=y
BR2_ROOTFS_SKELETON_CUSTOM_PATH="$(CONFIG_DIR)/rootfs-skeleton"
BR2_INIT_SYSTEMD=y
BR2_ROOTFS_DEVICE_TABLE="system/device_table.txt $(CONFIG_DIR)/device_table.txt"
BR2_ROOTFS_DEVICE_TABLE_SUPPORTS_EXTENDED_ATTRIBUTES=y
BR2_SYSTEM_DEFAULT_PATH="/usr/local/sbin:/usr/local/bin:/usr/bin:/usr/sbin:/bin:/sbin"
BR2_GENERATE_LOCALE="C"
BR2_ROOTFS_OVERLAY="$(CONFIG_DIR)/rootfs-overlay"
BR2_ROOTFS_POST_FAKEROOT_SCRIPT="$(CONFIG_DIR)/rootfs-post-fakeroot.sh"
BR2_ROOTFS_POST_IMAGE_SCRIPT="$(CONFIG_DIR)/rootfs-post-image.sh"
BR2_LINUX_KERNEL=y
BR2_LINUX_KERNEL_CUSTOM_TARBALL=y
BR2_LINUX_KERNEL_CUSTOM_TARBALL_LOCATION="$(call github,raspberrypi,linux,` + testNewVersion + `)/linux-` + testNewVersion + `.tar.gz"
BR2_LINUX_KERNEL_DEFCONFIG="bcm2711"
BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="$(CONFIG_DIR)/linux.defconfig"
BR2_LINUX_KERNEL_XZ=y
BR2_LINUX_KERNEL_DTS_SUPPORT=y
BR2_LINUX_KERNEL_DTB_IS_SELF_BUILT=y
BR2_LINUX_KERNEL_INTREE_DTS_NAME="broadcom/bcm2711-rpi-4-b"
`)

func TestSetVersion(t *testing.T) {
	files := map[string][]byte{}
	for filename, tc := range testCases {
		files[filename] = tc.currentContent
	}

	d := DependencyLinux{}
	workdir := dependency.TestPrepareWorkdir(t, files)

	if err := d.SetVersion(workdir, testNewVersion); err != nil {
		t.Error(err)
	}
	c, err := os.ReadFile(filepath.Join(workdir, d.Files()[0]))
	if err != nil {
		t.Error(err)
	}
	if !bytes.Equal(c, testFileNewVersion) {
		t.Errorf("unexpected value, want %q, got %q", testFileNewVersion, string(c))
	}
}

func TestGetCommitMessageFormat(t *testing.T) {
	d := DependencyLinux{}
	want := "linux: upgrade linux-rpi to %s"
	got := d.GetCommitMessageFormat()
	if got != want {
		t.Errorf("unexpected value, want %q, got %q", want, got)
	}
}
