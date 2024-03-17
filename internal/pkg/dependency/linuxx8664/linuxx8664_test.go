package linuxx8664

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
)

func TestName(t *testing.T) {
	d := DependencyLinux{}

	want := "linux-x86_64"
	got := d.Name()

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFiles(t *testing.T) {
	want := []string{"configs/simplek8s_pc_x86_64_efi_bios.defconfig"}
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

	rVersion := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}

var testCurrentVersion = "6.1.46"

var testFileCurrentVersion = []byte(`BR2_x86_64=y
BR2_TOOLCHAIN_EXTERNAL=y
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
BR2_LINUX_KERNEL_CUSTOM_VERSION=y
BR2_LINUX_KERNEL_CUSTOM_VERSION_VALUE="` + testCurrentVersion + `"
BR2_LINUX_KERNEL_USE_ARCH_DEFAULT_CONFIG=y
BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="$(CONFIG_DIR)/linux.defconfig"
`)

func TestFetchCommitedVersion(t *testing.T) {
	d := DependencyLinux{}
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		d.Files()[0]: testFileCurrentVersion,
	})

	versions, err := d.FetchCommitedVersion(dependency.Params{
		Workdir: workdir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range versions {
		if version != testCurrentVersion {
			t.Fatalf("got %q, want %q", version, testCurrentVersion)
		}
	}
}

var testNewVersion = "2.3.4"

var testFileNewVersion = []byte(`BR2_x86_64=y
BR2_TOOLCHAIN_EXTERNAL=y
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
BR2_LINUX_KERNEL_CUSTOM_VERSION=y
BR2_LINUX_KERNEL_CUSTOM_VERSION_VALUE="` + testNewVersion + `"
BR2_LINUX_KERNEL_USE_ARCH_DEFAULT_CONFIG=y
BR2_LINUX_KERNEL_CONFIG_FRAGMENT_FILES="$(CONFIG_DIR)/linux.defconfig"
`)

func TestSetVersion(t *testing.T) {
	d := DependencyLinux{}
	workdir := dependency.TestPrepareWorkdir(t, map[string][]byte{
		d.Files()[0]: testFileCurrentVersion,
	})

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
	want := "linux: upgrade linux-x86_64 to %s"
	got := d.GetCommitMessageFormat()
	if got != want {
		t.Errorf("unexpected value, want %q, got %q", want, got)
	}
}
