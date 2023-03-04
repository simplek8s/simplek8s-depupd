package dependency

import (
	"regexp"
	"testing"
)

func TestKubernetesFetchLatestVersion(t *testing.T) {
	dk := DependencyKubecmd{}

	version, err := dk.FetchLatestVersion()
	if err != nil {
		t.Fatal(err)
	}

	rVersion := regexp.MustCompile(`^\d\.\d\.\d$`)
	if rVersion.MatchString(version) {
		t.Fatalf("%s does not match %s", version, rVersion)
	}
}
