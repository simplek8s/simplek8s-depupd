package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/simplek8s/simplek8s-depupd/internal/pkg/depupd"
	"github.com/simplek8s/simplek8s-init/pkg/common"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

var Version string

func main() {
	if debug, _ := strconv.ParseBool(common.GetEnv("DEBUG", "false")); debug {
		log.SetLevel(log.DebugLevel)
		log.SetReportCaller(true)
	}
	defer log.Debug("done")

	app := &cli.App{
		Name:    "simplek8s-depupd",
		Usage:   "Creates new pull requests when a dependency is updated.",
		Version: Version,
		Flags: []cli.Flag{
			flagWorkdir,
			flagGitDoNotPush,
			flagGitUsername,
			flagGitPassword,
			flagGitSshPrivateFilename,
			flagGitAuthorName,
			flagGitAuthorEmail,
			flagGitKeyringFilename,
			flagGitKeyringPassphrase,
			flagGitKeyringKeyId,
			flagGitUrl,
			flagGitBranchFrom,
			flagGitBranchTo,
			flagGitNewBranchPrefix,
			flagPullRequestType,
			flagPullRequestEndpoint,
			flagNtfyClick,
			flagNtfyIcon,
			flagNtfyPriority,
			flagNtfyTags,
			flagNtfyUrl,
			flagApiGithubToken,
		},
		Action: func(cCtx *cli.Context) error {
			if cCtx.String(flagGitUrl.Name) == "" {
				return fmt.Errorf("git-url is required (flag or BOT_DEPUPD_GIT_URL)")
			}
			cli.VersionPrinter(cCtx)
			depupd.Update(depupd.ParamsUpdate{
				Workdir:               cCtx.String(flagWorkdir.Name),
				GitDoNotPush:          cCtx.Bool(flagGitDoNotPush.Name),
				GitUrl:                cCtx.String(flagGitUrl.Name),
				GitBranchFrom:         cCtx.String(flagGitBranchFrom.Name),
				GitBranchTo:           cCtx.String(flagGitBranchTo.Name),
				GitUsername:           cCtx.String(flagGitUsername.Name),
				GitSshPrivateFilename: cCtx.String(flagGitSshPrivateFilename.Name),
				GitPassword:           cCtx.String(flagGitPassword.Name),
				GitNewBranchPrefix:    cCtx.String(flagGitNewBranchPrefix.Name),
				GitKeyringFilename:    cCtx.String(flagGitKeyringFilename.Name),
				GitKeyringPassphrase:  cCtx.String(flagGitKeyringPassphrase.Name),
				GitKeyringKeyId:       cCtx.String(flagGitKeyringKeyId.Name),
				GitAuthorName:         cCtx.String(flagGitAuthorName.Name),
				GitAuthorEmail:        cCtx.String(flagGitAuthorEmail.Name),
				PullRequestType:       cCtx.String(flagPullRequestType.Name),
				PullRequestEndpoint:   cCtx.String(flagPullRequestEndpoint.Name),
				NtfyClick:             cCtx.String(flagNtfyClick.Name),
				NtfyIcon:              cCtx.String(flagNtfyIcon.Name),
				NtfyPriority:          cCtx.String(flagNtfyPriority.Name),
				NtfyTags:              cCtx.String(flagNtfyTags.Name),
				NtfyUrl:               cCtx.String(flagNtfyUrl.Name),
				ApiGithubToken:        cCtx.String(flagApiGithubToken.Name),
			})
			return nil
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		panic(err)
	}
}
