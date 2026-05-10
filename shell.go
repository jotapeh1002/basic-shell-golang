package main

import (
	"bufio"
	"fmt"
	"os"
	"os/user"
	"strings"
)

const shellName = "msh"

// Cores ANSI
const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	blue   = "\033[34m"
)

func shellInit() {
	fmt.Print(bold + cyan)
	fmt.Println()
	fmt.Println(" ⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⣿⣿⡿⠟⠉⠁⠄⠄⠄⠄⠉⠉⠙⠻⣿⣿⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⣿⡿⠄⠄⣀⣤⣦⣶⣦⣦⣤⣤⣠⣀⠄⠹⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⠟⠁⠄⠘⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣧⠄⠹⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⡏⠄⢂⠄⠄⠸⠻⠿⠿⣿⣿⣿⣿⠿⠟⢿⡿⡀⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⡇⠄⠈⠄⠄⠄⠄⠄⠄⠄⢹⣇⣀⣄⣘⣹⣇⣇⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⡇⠄⠄⠄⠰⠄⣀⡀⣤⡀⢨⣿⣾⣧⣷⣿⣿⣬⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⠄⠄⠄⠄⠄⠘⣿⡟⠄⢀⣩⣽⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⡇⠄⠄⠄⠄⠰⣏⠄⠈⢨⣍⣉⣛⣽⣿⣿⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⣿⣶⡀⠄⠄⠄⠛⢀⢄⢰⣽⣿⣿⣿⣿⢟⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⣿⣿⣷⠄⠄⠄⠄⠄⠄⠈⢃⡙⢛⡻⣻⣿⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⣿⣿⣿⠏⠄⠄⠄⠄⠄⠄⠄⢠⣶⣶⣾⣿⡿⣿⣿⣿⣿⣿⣿")
	fmt.Println(" ⣿⣿⣿⠿⠛⠁⠄⠄⢺⣶⣦⡀⠄⠄⢰⣻⢿⣿⣿⡇⠈⠻⣿⣿⣿⣿")
	fmt.Println(" ⠉⠁⠄⠄⠄⠄⠄⠄⠄⠻⣿⣿⡷⠆⠄⢓⢿⣿⣿⡇⠄⠄⠄⠄⠉⠙")
	fmt.Println(" ⠄⠄⠄⠄⠄⠄⠄⠄⠄⠄⢻⠏⠄⠄⠐⠄⣄⠹⣿⡇⠄⠄⠄⠄⠄⠄")
	fmt.Println(" ⠄⠄⠄⠄⠄⠄⠄⠄⠄⠄⠄⢷⣤⡠⠄⢸⣿⣿⣮⠄⠄⠄⠄⠄⠄⠄")
	fmt.Println(" ⠄⠄⠄⠄⠄⠄⠄⠄⠄⠄⠄⠘⣯⠄⠄⠈⢿⣿⣿⠄⠄⠄⠄⠄⠄⠄")
	fmt.Print(reset)
	fmt.Println(
		green + "\n" +
			green + "> VERSION:" + reset + " SHELL-V1\n" +
			green + "> DESCRIPTION:" + reset + " Basic shell written in golang\n" +
			green + "> DEVELOPER:" + reset + " www.github.com/jotapeh1002/basic-shell-golang" + reset,
		)
	fmt.Println("\n> Type HELP to display the commands.\n")
}

func shellLoop() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "?"
		}

		users, _ := user.Current()

		fmt.Printf(bold+green + "%s"+ reset + ": %s" +"\n"+red+" ⤷ "+reset+bold+reset,users.Username, cwd)

		if !scanner.Scan() {
			fmt.Println("No command executed.")
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			fmt.Println("No command executed.")
			continue
		}

		args := strings.Fields(input)
		execute(args)
	}
}
