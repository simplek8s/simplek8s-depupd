package main

import (
	"os"
	"strconv"

	"github.com/jlsalvador/simplek8s-depupd/internal/pkg/bot"
	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

var Version string

func main() {
	if debug, _ := strconv.ParseBool(common.GetEnv("DEBUG", "false")); debug || common.IsCmdlineDebug() {
		log.SetLevel(log.DebugLevel)
		log.SetReportCaller(true)
	}
	defer log.Debug("done")

	app := &cli.App{
		Name:  "simplek8s-bot-depupd",
		Usage: "Creates new pull requests when a dependency is updated.",
		Flags: flags,
		Action: func(cCtx *cli.Context) error {
			bot.Update(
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
				cCtx.String(flagPullRequestType.Name),
				cCtx.String(flagPullRequestEndpoint.Name),
			)
			return nil
		},
	}

	err := app.Run(os.Args)
	common.CheckIfError(err)
}
