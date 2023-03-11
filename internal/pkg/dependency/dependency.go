package dependency

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
)

type Dependency interface {
	Name() string
	FetchCommitedVersion(workdir string) (string, error)
	FetchLatestVersion() (string, error)
	SetVersion(workdir string, version string) error
	Files() []string
}

func FetchVersionFromFilenameByRegexp(filename string, rVersion *regexp.Regexp) (string, error) {
	groupName := "version"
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
		return match[rVersion.SubexpIndex(groupName)], nil
	}
	return "", fmt.Errorf("can not find %q from %q using regexp %q", groupName, filename, rVersion)
}

func TestPrepareWorkdir(t *testing.T, relativeFilename string, content []byte) (workdir string) {
	workdir = t.TempDir()
	filename := filepath.Join(workdir, relativeFilename)
	path := filepath.Dir(filename)

	err := os.MkdirAll(path, 0755)
	if err != nil {
		t.Error(err)
	}

	err = os.WriteFile(filename, content, 0644)
	if err != nil {
		t.Error(err)
	}

	return workdir
}
