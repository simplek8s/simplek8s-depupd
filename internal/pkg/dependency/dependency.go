package dependency

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
)

type Params struct {
	Workdir     string
	GithubToken string
}

type Dependency interface {
	Name() string
	IsUpdateAvailable(params Params) (updateAvailable bool, currentVersion string, newVersion string, err error)
	FetchCommittedVersion(params Params) (committedVersionForEachFile map[string]string, err error)
	FetchLatestVersion(params Params) (string, error)
	SetVersion(workdir string, version string) error
	Files() []string
	GetCommitMessageFormat() string
}

const RegExpVersionPattern = `(?P<version>(?:v)?\d+\.\d+\.\d+(?:-([\.\w]+))?)`

var RegExpVersion = regexp.MustCompile(`^` + RegExpVersionPattern + `$`)
var RegExpInstallVersion = regexp.MustCompile(`^INSTALL_VERSION="` + RegExpVersionPattern + `"$`)

func FetchCommittedVersionByRegexp(params Params, files []string, rVersion *regexp.Regexp) (map[string]string, error) {
	result := map[string]string{}
	for _, file := range files {
		filename := filepath.Join(params.Workdir, file)
		version, err := FetchVersionFromFilenameByRegexp(filename, rVersion)
		common.CheckIfError(err)
		result[file] = version
	}
	return result, nil
}

// Returns true if newVersion is newest than currentVersion
func CompareVersions(currentVersion string, newVersion string) bool {
	o, err := version.NewVersion(currentVersion)
	common.CheckIfError(err)
	n, err := version.NewVersion(newVersion)
	common.CheckIfError(err)
	return n.GreaterThan(o)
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

func TestPrepareWorkdir(t *testing.T, files map[string][]byte) (workdir string) {
	workdir = t.TempDir()

	for relativeFilename, content := range files {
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
	}

	return workdir
}
