package main

import (
	"log"
	"os"
	"time"

	"github.com/mitchellh/cli"
)

type Now struct{}

func (n *Now) Help() string {
	// コマンドのパターン等を説明
	return "main now"
}

func (n *Now) Run(args []string) int {
	log.Println(time.Now())

	// 正常終了時は0
	return 0
}

func (n *Now) Synopsis() string {
	return "現在の時刻を返します"
}

func main() {
	c := cli.NewCLI("main", "1.0.0")
	c.Args = os.Args[1:]

	// Sub Commands
	c.Commands = map[string]cli.CommandFactory{
		"now": func() (cli.Command, error) {
			return &Now{}, nil
		},
	}

	exitStatus, err := c.Run()

	if err != nil {
		log.Println(err)
	}

	os.Exit(exitStatus)
}
