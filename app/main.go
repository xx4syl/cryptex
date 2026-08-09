package main

import (
	"cryptex/app/cmd"
	cryptex "cryptex/pkg"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) == 1 {
		showUsage()
		return
	}

	if os.Args[1] == "version" {
		showVersion()
		return
	}

	if command, ok := commands[os.Args[1]]; ok {
		command(os.Args[2:])
	} else {
		fmt.Printf("unknown command '%s'\n\n", os.Args[1])
		showCommands()
	}
}

var commands = map[string]func([]string){
	"create":   cmd.Create,
	"set":      cmd.Set,
	"generate": cmd.Generate,
	"get":      cmd.Get,
	"keys":     cmd.Keys,
	"delete":   cmd.Delete,
	"change":   cmd.Change,
}

func showUsage() {
	showVersion()
	fmt.Println()

	fmt.Println("cryptex [command] [...flags]")
	fmt.Println()

	showCommands()
}

func showVersion() {
	fmt.Printf("%v v%v\n", strings.Title(cryptex.Name), cryptex.Version)
}

func showCommands() {
	fmt.Println("commands:")

	fmt.Println("\tversion")
	fmt.Println("\tcreate")
	fmt.Println("\tset")
	fmt.Println("\tgenerate")
	fmt.Println("\tget")
	fmt.Println("\tkeys")
	fmt.Println("\tdelete")
	fmt.Println("\tchange [password|iterations]")
}
