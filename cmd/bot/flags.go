package main

import (
	"github.com/urfave/cli/v2"
)

var flagWorkdir = &cli.StringFlag{
	Name:        "workdir",
	DefaultText: "./workdir",
}
var flagGitUsername = &cli.StringFlag{
	Name:        "git-username",
	DefaultText: "bot.depupd",
}
var flagGitPassword = &cli.StringFlag{
	Name: "git-password",
}
var flagGitSshPrivateFilename = &cli.StringFlag{
	Name: "git-ssh-private-filename",
}
var flagGitAuthorName = &cli.StringFlag{
	Name:        "git-author-name",
	DefaultText: "Bot DepUpd",
}
var flagGitAuthorEmail = &cli.StringFlag{
	Name:        "git-author-email",
	DefaultText: "salvador.joseluis+bot.depdup@gmail.com",
}
var flagGitCommitMessage = &cli.StringFlag{
	Name:        "git-commit-message",
	DefaultText: "rootfs: upgrade %s to %s",
}
var flagGitKeyringFilename = &cli.StringFlag{
	Name: "git-keyring-filename",
}
var flagGitKeyringPassphrase = &cli.StringFlag{
	Name: "git-keyring-passphrase",
}
var flagGitUrl = &cli.StringFlag{
	Name: "git-url",
	//DefaultText: "ssh://git@example.org/simplek8s/simplek8s-buildroot.git",
	DefaultText: "https://git.example.org/simplek8s/simplek8s-buildroot.git",
}
var flagGitBranchFrom = &cli.StringFlag{
	Name:        "git-branch-from",
	DefaultText: "main",
}
var flagGitNewBranchPrefix = &cli.StringFlag{
	Name:        "git-new-branch-prefix",
	DefaultText: "depupd/",
}
var flagPullRequestType = &cli.StringFlag{
	Name:        "pullrequest-type",
	DefaultText: "gitea",
}
var flagPullRequestUsername = &cli.StringFlag{
	Name:        "pullrequest-username",
	DefaultText: "bot.depupd",
}
var flagPullRequestPassword = &cli.StringFlag{
	Name: "pullrequest-password",
}
var flagPullRequestUrl = &cli.StringFlag{
	Name:        "pullrequest-url",
	DefaultText: "https://git.example.org/api/v1/repos/simplek8s/simplek8s-buildroot",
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
	flagPullRequestUsername,
	flagPullRequestPassword,
	flagPullRequestUrl,
}
