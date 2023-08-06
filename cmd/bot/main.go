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
		Flags: []cli.Flag{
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
			flagApiGithubToken,
		},
		Action: func(cCtx *cli.Context) error {
			bot.Update(bot.ParamsUpdate{
				Workdir:               cCtx.String(flagWorkdir.Name),
				GitUrl:                cCtx.String(flagGitUrl.Name),
				GitBranchFrom:         cCtx.String(flagGitBranchFrom.Name),
				GitUsername:           cCtx.String(flagGitUsername.Name),
				GitSshPrivateFilename: cCtx.String(flagGitSshPrivateFilename.Name),
				GitPassword:           cCtx.String(flagGitPassword.Name),
				GitNewBranchPrefix:    cCtx.String(flagGitNewBranchPrefix.Name),
				GitCommitMessage:      cCtx.String(flagGitCommitMessage.Name),
				GitKeyringFilename:    cCtx.String(flagGitKeyringFilename.Name),
				GitKeyringPassphrase:  cCtx.String(flagGitKeyringPassphrase.Name),
				GitAuthorName:         cCtx.String(flagGitAuthorName.Name),
				GitAuthorEmail:        cCtx.String(flagGitAuthorEmail.Name),
				PullRequestType:       cCtx.String(flagPullRequestType.Name),
				PullRequestEndpoint:   cCtx.String(flagPullRequestEndpoint.Name),
				ApiGithubToken:        cCtx.String(flagApiGithubToken.Name),
			})
			return nil
		},
	}

	err := app.Run(os.Args)
	common.CheckIfError(err)
}
