package main

import (
	"fmt"
	"os"

	"github.com/urMatriarch/blog-aggregator/internal/config"
	"github.com/urMatriarch/blog-aggregator/internal/handler"
)

func main() {
	cfg, err := config.Read()
	if err != nil{
		fmt.Println(err)
	}

	state := handler.State{Config: &cfg,}
	commands := handler.Commands{CommandMap: make(map[string]func(*handler.State, handler.Command)error),}

	commands.Register("login", handler.HandlerLogin)

	cliArguments := os.Args
	if len(cliArguments) < 2{
		fmt.Println("Not enough arguments provided")
		os.Exit(1)
	}
	commandName, commandArguments := cliArguments[1], cliArguments[2:len(cliArguments)]
	command := handler.Command{
		Name:		commandName,
		Arguments: 	commandArguments,
	}

	if err = commands.Run(&state, command); err != nil{
		fmt.Println(err)
		os.Exit(1)
	}
}