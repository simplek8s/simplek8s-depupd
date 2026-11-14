package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/urfave/cli/v2"
)

// unsetGitPasswordEnv makes sure BOT_DEPUPD_GIT_PASSWORD does not take
// precedence over the source under test.
func unsetGitPasswordEnv(t *testing.T) {
	t.Helper()

	for _, envVar := range flagGitPassword.EnvVars {
		if value, ok := os.LookupEnv(envVar); ok {
			os.Unsetenv(envVar)
			t.Cleanup(func() { os.Setenv(envVar, value) })
		}
	}
}

// runGitPassword runs a minimal app with the git-password flag and returns the
// value that the app action would consume.
func runGitPassword(t *testing.T, args []string) string {
	t.Helper()

	var got string

	app := &cli.App{
		Flags: []cli.Flag{flagGitPassword},
		Action: func(cCtx *cli.Context) error {
			got = cCtx.String(flagGitPassword.Name)

			return nil
		},
	}

	if err := app.Run(args); err != nil {
		t.Fatalf("Run(%q): %v", args, err)
	}

	return got
}

func TestGitPasswordFromFileIsTrimmed(t *testing.T) {
	unsetGitPasswordEnv(t)

	filename := filepath.Join(t.TempDir(), "passwd")
	if err := os.WriteFile(filename, []byte("s3cr3t\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	originalFilePath := flagGitPassword.FilePath
	flagGitPassword.FilePath = filename
	t.Cleanup(func() { flagGitPassword.FilePath = originalFilePath })

	if got := runGitPassword(t, []string{"test"}); got != "s3cr3t" {
		t.Fatalf("git-password = %q, want %q", got, "s3cr3t")
	}
}

func TestGitPasswordFromFlagIsTrimmed(t *testing.T) {
	unsetGitPasswordEnv(t)

	if got := runGitPassword(t, []string{"test", "--git-password", "  s3cr3t \n"}); got != "s3cr3t" {
		t.Fatalf("git-password = %q, want %q", got, "s3cr3t")
	}
}

func TestGitPasswordFromEnvIsTrimmed(t *testing.T) {
	unsetGitPasswordEnv(t)

	t.Setenv("BOT_DEPUPD_GIT_PASSWORD", "s3cr3t\n")

	if got := runGitPassword(t, []string{"test"}); got != "s3cr3t" {
		t.Fatalf("git-password = %q, want %q", got, "s3cr3t")
	}
}
