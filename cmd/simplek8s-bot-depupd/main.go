package main

import (
	"os"

	simplek8sbotdepupd "github.com/jlsalvador/simplek8s-depupd/internal/simplek8s-bot-depupd"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/urfave/cli/v2"
)

var Version string

func main() {
	app := &cli.App{
		Name:  "simplek8s-bot-depupd",
		Usage: "Creates new pull requests when a dependency is updated.",
		Flags: flags,
		Action: func(cCtx *cli.Context) error {
			simplek8sbotdepupd.Update(
				cCtx.String(flagWorkdir.Name),
				cCtx.String(flagGitUrl.Name),
				cCtx.String(flagGitBranchFrom.Name),
				cCtx.String(flagGitUsername.Name),
				cCtx.String(flagGitSshPrivateFilename.Name),
				cCtx.String(flagGitPassword.Name),
				cCtx.String(flagGitNewBranchPrefix.Name),
				cCtx.String(flagGitCommitMessage.Name),
				cCtx.String(flagGitKeyringFilename.Name),
				cCtx.String(flagGitKeyringPassphrase.Name),
				cCtx.String(flagGitAuthorName.Name),
				cCtx.String(flagGitAuthorEmail.Name),
			)
			return nil
		},
	}

	err := app.Run(os.Args)
	common.CheckIfError(err)
}
