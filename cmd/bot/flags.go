package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/urfave/cli/v2"
)

const (
	CATEGORY_API         = "Api"
	CATEGORY_GIT         = "Git"
	CATEGORY_PULLREQUEST = "Pull request"

	PULLREQUEST_TYPE_GITEA = "gitea"
	PULLREQUEST_TYPE_NONE  = "none"
)

var (
	PULLREQUEST_TYPES = []string{PULLREQUEST_TYPE_NONE, PULLREQUEST_TYPE_GITEA}
)

var flagWorkdir = &cli.StringFlag{
	Name:    "workdir",
	Value:   "./workdir",
	EnvVars: []string{"BOT_DEPUPD_WORKDIR"},
}
var flagGitUsername = &cli.StringFlag{
	Name:     "git-username",
	Value:    "simplek8s-bot-depupd",
	EnvVars:  []string{"BOT_DEPUPD_GIT_USERNAME"},
	Category: CATEGORY_GIT,
}
var flagGitPassword = &cli.StringFlag{
	Name:     "git-password",
	EnvVars:  []string{"BOT_DEPUPD_GIT_PASSWORD"},
	Category: CATEGORY_GIT,
	FilePath: "./private/passwd",
}
var flagGitSshPrivateFilename = &cli.StringFlag{
	Name:     "git-ssh-private-filename",
	Category: CATEGORY_GIT,
}
var flagGitAuthorName = &cli.StringFlag{
	Name:     "git-author-name",
	Value:    "Bot SimpleK8s-DepUpd",
	Category: CATEGORY_GIT,
}
var flagGitAuthorEmail = &cli.StringFlag{
	Name:     "git-author-email",
	Value:    "salvador.joseluis+bot.simplek8s-depdup@gmail.com",
	Category: CATEGORY_GIT,
}
var flagGitCommitMessage = &cli.StringFlag{
	Name:     "git-commit-message",
	Value:    "rootfs: upgrade %s to %s",
	Category: CATEGORY_GIT,
}
var flagGitKeyringFilename = &cli.StringFlag{
	Name:     "git-keyring-filename",
	Value:    "./private/bot.asc",
	EnvVars:  []string{"BOT_DEPUPD_GIT_KEYRING_FILENAME"},
	Category: CATEGORY_GIT,
}
var flagGitKeyringPassphrase = &cli.StringFlag{
	Name:     "git-keyring-passphrase",
	Category: CATEGORY_GIT,
}
var flagGitUrl = &cli.StringFlag{
	Name: "git-url",
	//Value: "ssh://git@example.org/simplek8s/simplek8s-buildroot.git",
	Value:    "https://git.example.org/simplek8s/simplek8s-buildroot.git",
	Category: CATEGORY_GIT,
}
var flagGitBranchFrom = &cli.StringFlag{
	Name:     "git-branch-from",
	Value:    "main",
	Category: CATEGORY_GIT,
}
var flagGitNewBranchPrefix = &cli.StringFlag{
	Name:     "git-new-branch-prefix",
	Value:    "depupd/",
	Category: CATEGORY_GIT,
}

var flagPullRequestType = &cli.StringFlag{
	Name:     "pullrequest-type",
	Value:    "none",
	Category: CATEGORY_PULLREQUEST,
	Usage:    `Could be "none" or "gitea"`,
	Action: func(c *cli.Context, v string) error {
		if !common.IsStringInList(v, PULLREQUEST_TYPES) {
			return fmt.Errorf("%s not valid, must be one of %q", v, PULLREQUEST_TYPES)
		}
		return nil
	},
}
var flagPullRequestEndpoint = &cli.StringFlag{
	Name:     "pullrequest-endpoint",
	Value:    "https://git.example.org/api/v1/",
	Category: CATEGORY_PULLREQUEST,
}

var flagApiGithubToken = &cli.StringFlag{
	Name:     "github-token",
	Usage:    "Authenticated requests get a higher rate limit",
	EnvVars:  []string{"BOT_DEPUPD_API_GITHUB_TOKEN"},
	Category: CATEGORY_API,
}

func init() {
	wd, err := os.Getwd()
	common.CheckIfError(err)

	flagWorkdir.Value = filepath.Join(wd, flagWorkdir.Value)
	flagGitKeyringFilename.Value = filepath.Join(wd, flagGitKeyringFilename.Value)
}
