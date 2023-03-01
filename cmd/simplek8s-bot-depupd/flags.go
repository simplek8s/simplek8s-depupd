package main

import (
	"github.com/urfave/cli/v2"
)

var flags = []cli.Flag{
	&cli.StringFlag{
		Name:        "workdir",
		DefaultText: "./workdir",
	},
	&cli.StringFlag{
		Name:        "git-username",
		DefaultText: "bot.depupd",
	},
	&cli.StringFlag{
		Name: "git-password",
	},
	&cli.StringFlag{
		Name: "git-ssh-private-filename",
	},
	&cli.StringFlag{
		Name:        "git-author-name",
		DefaultText: "Bot DepUpd",
	},
	&cli.StringFlag{
		Name:        "git-author-email",
		DefaultText: "salvador.joseluis+bot.depdup@gmail.com",
	},
	&cli.StringFlag{
		Name:        "git-commit-message",
		DefaultText: "rootfs: upgrade %s to %s",
	},
	&cli.StringFlag{
		Name: "git-keyring-filename",
	},
	&cli.StringFlag{
		Name: "git-keyring-passphrase",
	},
	&cli.StringFlag{
		Name: "git-url",
		//DefaultText: "ssh://git@example.org/simplek8s/simplek8s-buildroot.git",
		DefaultText: "https://git.example.org/simplek8s/simplek8s-buildroot.git",
	},
	&cli.StringFlag{
		Name:        "git-branch-from",
		DefaultText: "main",
	},
	&cli.StringFlag{
		Name:        "git-new-branch-prefix",
		DefaultText: "depupd/",
	},
	&cli.StringFlag{
		Name:        "pullrequest-type",
		DefaultText: "gitea",
	},
	&cli.StringFlag{
		Name:        "pullrequest-username",
		DefaultText: "bot.depupd",
	},
	&cli.StringFlag{
		Name: "pullrequest-password",
	},
	&cli.StringFlag{
		Name:        "pullrequest-url",
		DefaultText: "https://git.example.org/api/v1/repos/simplek8s/simplek8s-buildroot",
	},
}
