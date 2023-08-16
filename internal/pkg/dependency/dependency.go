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

type ParamsFetchLatestVersion struct {
	GithubToken string
}

type Dependency interface {
	Name() string
	FetchCommitedVersion(workdir string) (string, error)
	FetchLatestVersion(params ParamsFetchLatestVersion) (string, error)
	SetVersion(workdir string, version string) error
	Files() []string
	GetCommitMessageFormat() string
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

func SetVersionForFilename(filename string, rLine *regexp.Regexp, newLine string) error {
	var content string
	// Launch the next as a function, in order to close the file before call `os.WriteFile`
	func() {
		file, err := os.OpenFile(filename, os.O_RDONLY, 0644)
		common.CheckIfError(err)
		defer file.Close()

		s := bufio.NewScanner(file)
		for s.Scan() {
			line := s.Text()
			if rLine.MatchString(line) {
				content += newLine
			} else {
				content += line + "\n"
			}
		}
	}()
	return os.WriteFile(filename, []byte(content), 0644)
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
