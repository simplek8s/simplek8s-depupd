package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/urfave/cli/v2"
)

const (
	CATEGORY_API           = "Api"
	CATEGORY_GIT           = "Git"
	CATEGORY_PULLREQUEST   = "Pull request"
	CATEGORY_NOTIFICATIONS = "Notifications"

	PULLREQUEST_TYPE_GITEA = "gitea"
	PULLREQUEST_TYPE_NONE  = "none"

	FLAG_GIT_PASSWORD = "git-password"
)

var (
	PULLREQUEST_TYPES = []string{PULLREQUEST_TYPE_NONE, PULLREQUEST_TYPE_GITEA}
)

// Path flags
var (
	flagWorkdir = &cli.StringFlag{
		EnvVars: []string{"BOT_DEPUPD_WORKDIR"},
		Name:    "workdir",
		Value:   "./workdir",
	}
)

// GIT flags
var (
	flagGitDoNotPush = &cli.BoolFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_DONOTPUSH"},
		Name:     "git-donotpush",
		Value:    false,
	}

	flagGitUsername = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_USERNAME"},
		Name:     "git-username",
		Value:    "simplek8s-depupd",
	}

	flagGitPassword = &cli.StringFlag{
		// Secrets read from a file usually end with a newline, and cli uses the
		// file content verbatim; trim it (and any stray whitespace) here.
		Action: func(cCtx *cli.Context, v string) error {
			return cCtx.Set(FLAG_GIT_PASSWORD, strings.TrimSpace(v))
		},
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_PASSWORD"},
		FilePath: "./private/passwd",
		Name:     FLAG_GIT_PASSWORD,
	}

	flagGitSshPrivateFilename = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_SSH_PRIVATE_FILENAME"},
		Name:     "git-ssh-private-filename",
	}

	flagGitAuthorName = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_AUTHOR_NAME"},
		Name:     "git-author-name",
		Value:    "Bot SimpleK8s-DepUpd",
	}

	flagGitAuthorEmail = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_AUTHOR_EMAIL"},
		Name:     "git-author-email",
		Value:    "salvador.joseluis+bot.simplek8s-depdup@gmail.com",
	}

	flagGitKeyringFilename = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_KEYRING_FILENAME"},
		Name:     "git-keyring-filename",
		Value:    "./private/bot.asc",
	}

	flagGitKeyringPassphrase = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_KEYRING_PASSPHRASE"},
		Name:     "git-keyring-passphrase",
	}

	flagGitKeyringKeyId = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_KEYRING_KEYID"},
		Name:     "git-keyring-keyid",
	}

	flagGitUrl = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_URL"},
		Name:     "git-url",
		Usage:    "Git repository to update (or set BOT_DEPUPD_GIT_URL)",
	}

	flagGitBranchFrom = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_BRANCH_FROM"},
		Name:     "git-branch-from",
		Value:    "main",
	}

	flagGitBranchTo = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_BRANCH_TO"},
		Name:     "git-branch-to",
		Value:    "",
	}

	flagGitNewBranchPrefix = &cli.StringFlag{
		Category: CATEGORY_GIT,
		EnvVars:  []string{"BOT_DEPUPD_GIT_NEW_BRANCH_PREFIX"},
		Name:     "git-new-branch-prefix",
		Value:    "depupd/",
	}
)

// Pull Request flags
var (
	flagPullRequestType = &cli.StringFlag{
		Action: func(c *cli.Context, v string) error {
			if !slices.Contains(PULLREQUEST_TYPES, v) {
				return fmt.Errorf("%s not valid, must be one of %q", v, PULLREQUEST_TYPES)
			}
			return nil
		},
		Category: CATEGORY_PULLREQUEST,
		EnvVars:  []string{"BOT_DEPUPD_PULLREQUEST_TYPE"},
		Name:     "pullrequest-type",
		Usage:    `Could be "none" or "gitea"`,
		Value:    "none",
	}

	flagPullRequestEndpoint = &cli.StringFlag{
		Category: CATEGORY_PULLREQUEST,
		EnvVars:  []string{"BOT_DEPUPD_PULLREQUEST_ENDPOINT"},
		Name:     "pullrequest-endpoint",
		Usage:    "e.g. https://git.example.org/api/v1/ (or set BOT_DEPUPD_PULLREQUEST_ENDPOINT)",
	}
)

// Notifications
var (
	flagNtfyClick = &cli.StringFlag{
		Category: CATEGORY_NOTIFICATIONS,
		EnvVars:  []string{"BOT_DEPUPD_NTFY_CLICK"},
		Name:     "ntfy-click",
		Usage:    "e.g. https://example.org",
	}
	flagNtfyIcon = &cli.StringFlag{
		Category: CATEGORY_NOTIFICATIONS,
		EnvVars:  []string{"BOT_DEPUPD_NTFY_ICON"},
		Name:     "ntfy-icon",
		Usage:    "e.g. https://simplek8s.org/favicon.png",
	}
	flagNtfyPriority = &cli.StringFlag{
		Category: CATEGORY_NOTIFICATIONS,
		EnvVars:  []string{"BOT_DEPUPD_NTFY_PRIORITY"},
		Name:     "ntfy-priority",
		Usage:    "e.g. low",
	}
	flagNtfyTags = &cli.StringFlag{
		Category: CATEGORY_NOTIFICATIONS,
		EnvVars:  []string{"BOT_DEPUPD_NTFY_TAGS"},
		Name:     "ntfy-tags",
		Usage:    "e.g. horse,unicorn",
	}
	flagNtfyUrl = &cli.StringFlag{
		Category: CATEGORY_NOTIFICATIONS,
		EnvVars:  []string{"BOT_DEPUPD_NTFY_URL"},
		Name:     "ntfy-url",
		Usage:    "e.g. https://ntfy.sh/mytopic",
	}
)

// API flags
var (
	flagApiGithubToken = &cli.StringFlag{
		Category: CATEGORY_API,
		EnvVars:  []string{"BOT_DEPUPD_API_GITHUB_TOKEN"},
		Name:     "github-token",
		Usage:    "Authenticated requests get a higher rate limit",
	}
)

func init() {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	flagWorkdir.Value = filepath.Join(wd, flagWorkdir.Value)
	flagGitKeyringFilename.Value = filepath.Join(wd, flagGitKeyringFilename.Value)
}
