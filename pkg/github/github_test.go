package github

import (
	"regexp"
	"testing"
)

func TestFetchGithubLatestTagName(t *testing.T) {
	version, _ := FetchGithubLatestTagName("containerd/containerd", nil)
	rVersion := regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

	if !rVersion.MatchString(version) {
		t.Errorf("unexpected value %q for regexp %q", version, rVersion)
	}
}
