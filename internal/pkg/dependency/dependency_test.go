package dependency_test

import (
	"testing"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/dependency"
)

func TestRegexpVersion(t *testing.T) {
	tests := []string{
		"1.3.0",
		"2.0.1-beta.2",
		"1.3.0-rc.1",
		"0.9.5-alpha.10",
		"3.4.0-release.42",
	}
	for _, test := range tests {
		if !dependency.RegExpVersion.MatchString(test) {
			t.Fatalf("%s does not match %s", test, dependency.RegExpVersion)
		}
	}
}
