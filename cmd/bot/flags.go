package main

import (
	"os"
	"path/filepath"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/urfave/cli/v2"
)

var flagWorkdir = &cli.StringFlag{
	Name:  "workdir",
	Value: "./workdir",
}
var flagGitUsername = &cli.StringFlag{
	Name:    "git-username",
	Value:   "bot.simplek8s-depupd",
	EnvVars: []string{"BOT_DEPUPD_GIT_USERNAME"},
}
var flagGitPassword = &cli.StringFlag{
	Name:    "git-password",
	EnvVars: []string{"BOT_DEPUPD_GIT_PASSWORD"},
}
var flagGitSshPrivateFilename = &cli.StringFlag{
	Name: "git-ssh-private-filename",
}
var flagGitAuthorName = &cli.StringFlag{
	Name:  "git-author-name",
	Value: "Bot SimpleK8s-DepUpd",
}
var flagGitAuthorEmail = &cli.StringFlag{
	Name:  "git-author-email",
	Value: "salvador.joseluis+bot.simplek8s-depdup@gmail.com",
}
var flagGitCommitMessage = &cli.StringFlag{
	Name:  "git-commit-message",
	Value: "rootfs: upgrade %s to %s",
}
var flagGitKeyringFilename = &cli.StringFlag{
	Name: "git-keyring-filename",
}
var flagGitKeyringPassphrase = &cli.StringFlag{
	Name: "git-keyring-passphrase",
}
var flagGitUrl = &cli.StringFlag{
	Name: "git-url",
	//Value: "ssh://git@example.org/simplek8s/simplek8s-buildroot.git",
	Value: "https://git.example.org/simplek8s/simplek8s-buildroot.git",
}
var flagGitBranchFrom = &cli.StringFlag{
	Name:  "git-branch-from",
	Value: "main",
}
var flagGitNewBranchPrefix = &cli.StringFlag{
	Name:  "git-new-branch-prefix",
	Value: "depupd/",
}
var flagPullRequestType = &cli.StringFlag{
	Name:  "pullrequest-type",
	Value: "gitea",
}
var flagPullRequestEndpoint = &cli.StringFlag{
	Name:  "pullrequest-endpoint",
	Value: "https://git.example.org/api/v1/",
}

var flags = []cli.Flag{
	flagWorkdir,
	flagGitUsername,
	flagGitPassword,
	flagGitSshPrivateFilename,
	flagGitAuthorName,
	flagGitAuthorEmail,
	flagGitCommitMessage,
	flagGitKeyringFilename,
	flagGitKeyringPassphrase,
	flagGitUrl,
	flagGitBranchFrom,
	flagGitNewBranchPrefix,
	flagPullRequestType,
	flagPullRequestEndpoint,
}

func init() {
	wd, err := os.Getwd()
	common.CheckIfError(err)

	flagWorkdir.Value = filepath.Join(wd, flagWorkdir.Value)
}
