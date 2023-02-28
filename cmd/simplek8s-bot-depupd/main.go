package main

import (
	"fmt"
	"os"

	"github.com/jlsalvador/simplek8s-depupd/pkg/common"
	"github.com/urfave/cli/v2"
)

var Version string

func main() {
	app := &cli.App{
		Name:  "simplek8s-bot-depupd",
		Usage: "Creates new pull requests when a dependency is updated.",
		Flags: flags,
		Action: func(*cli.Context) error {
			fmt.Println("boom! I say!")
			return nil
		},
	}

	err := app.Run(os.Args)
	common.CheckIfError(err)
}
