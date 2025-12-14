package main

import (
	"app/gomake"
	"fmt"
	"os"
)

func main() {
	cmd := gomake.Commands{
		{
			Name:       "build",
			Action:     gomake.Shell("go", "build", "cmd/main.go", "-o=dist/app"),
			Help:       "build main app",
			Creates:    "dist/app",
			Dependency: []string{},
		},
		{
			Name:       "run",
			Action:     gomake.Shell("./dist/app run -p $(PORT) -db dist/local.db"),
			Help:       "run main app",
			Creates:    "log.out",
			Dependency: []string{"dist/app", "dist/local.db"},
		},
		{
			Name:       "fixture",
			Action:     gomake.Shell("./dist/app fixture -o dist/local.db"),
			Help:       "run fixture to build starting point",
			Creates:    "dist/local.db",
			Dependency: []string{"dist/app"},
		},
		{
			Name: "stop",
			Action: func(arg []string) error {
				fmt.Println("send api call")
				return nil
			},
			Help:       "stop main app",
			Creates:    "",
			Dependency: []string{"dist/log.out"},
		},
		{
			Name:       "clean",
			Action:     gomake.Shell("rm -rf ./dist/app"),
			Help:       "stop main app",
			Creates:    "",
			Dependency: []string{},
		},
	}

	err := cmd.Run(os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
