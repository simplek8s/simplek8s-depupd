package github

import (
	"regexp"
	"testing"
)

func TestFetchGithubLatestTagName(t *testing.T) {
	version, _ := FetchLatestTagName("containerd/containerd", nil)
	rVersion := regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

	if !rVersion.MatchString(version) {
		t.Errorf("unexpected value %q for regexp %q", version, rVersion)
	}
}

func TestFetchHash(t *testing.T) {
	type tt struct {
		tag  string
		want string
	}
	project := "containerd/containerd"
	for _, tt := range []tt{
		{"tags/v1.7.6", "091922f03c2762540fd057fba91260237ff86acb"},
		{"heads/release/1.4", "9cc61520f4cd876b86e77edfeb88fbcd536d1f9d"}, // release/1.4 is a stale branch
	} {
		got, err := FetchHash(project, tt.tag, nil)
		if err != nil {
			t.Error(err)
		}
		if got != tt.want {
			t.Errorf("unexpected value, got %q, want %q, for tag %q", got, tt.want, tt.tag)
		}
	}
}
