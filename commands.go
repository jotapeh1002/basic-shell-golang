package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func cmdNav(args []string) {
	if len(args) < 2 {
		home, _ := os.UserHomeDir()
		os.Chdir(home)
		return
	}

	if err := os.Chdir(args[1]); err != nil {
		fmt.Printf(red+"cd: directory not found: %s\n"+reset, args[1])
	}
}

func cmdPath(args []string) {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println(red + "Failed to get current directory." + reset)
		return
	}

	fmt.Println(cwd)
}

func cmdDir(args []string) {
	path := "."

	if len(args) > 1 {
		path = args[1]
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Printf(red+"ls: could not open: %s\n"+reset, path)
		return
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() && !entries[j].IsDir() {
			return true
		}

		if !entries[i].IsDir() && entries[j].IsDir() {
			return false
		}

		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		if entry.IsDir() {
			fmt.Println(bold + blue + entry.Name() + "/" + reset)
		} else {
			fmt.Println(entry.Name())
		}
	}
}

func cmdNewD(args []string) {
	if len(args) < 2 {
		fmt.Println(yellow + "Usage: newd <name>" + reset)
		return
	}

	if err := os.MkdirAll(args[1], 0755); err != nil {
		fmt.Printf(red+"Failed to create directory: %s\n"+reset, args[1])
	} else {
		fmt.Printf(green+"Directory created: %s\n"+reset, args[1])
	}
}

func cmdDel(args []string) {
	if len(args) < 2 {
		fmt.Println(yellow + "Usage: del <file>" + reset)
		return
	}

	if err := os.RemoveAll(args[1]); err != nil {
		fmt.Printf(red+"Failed to delete: %s\n"+reset, args[1])
	} else {
		fmt.Printf(green+"Deleted: %s\n"+reset, args[1])
	}
}

func cmdRead(args []string) {
	if len(args) < 2 {
		fmt.Println(yellow + "Usage: read <file>" + reset)
		return
	}

	data, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Printf(red+"File not found: %s\n"+reset, args[1])
		return
	}

	fmt.Print(string(data))
}

func cmdNewF(args []string) {
	if len(args) < 2 {
		fmt.Println(yellow + "Usage: newf <file>" + reset)
		return
	}

	f, err := os.OpenFile(args[1], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf(red+"Failed to create file: %s\n"+reset, args[1])
		return
	}

	f.Close()

	fmt.Printf(green+"File created: %s\n"+reset, args[1])
}

func cmdWrite(args []string) {
	if len(args) < 3 {
		fmt.Println(yellow + "Usage: write <file> <text>" + reset)
		return
	}

	f, err := os.OpenFile(args[1], os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf(red+"Failed to open file: %s\n"+reset, args[1])
		return
	}

	defer f.Close()

	text := strings.Join(args[2:], " ")

	fmt.Fprintln(f, text)

	fmt.Printf(green+"Written to: %s\n"+reset, args[1])
}

func cmdEcho(args []string) {
	fmt.Println(strings.Join(args[1:], " "))
}

func cmdCls(args []string) {
	fmt.Print("\033[2J\033[H")
}

func cmdExit(args []string) {
	fmt.Println(cyan + "Goodbye!" + reset)
	os.Exit(0)
}

func cmdHelp(args []string) {
	fmt.Println(bold + "\n  Available commands:\n   " + reset)

	fmt.Println(cyan + "  dir                     " + reset + "— list files")
	fmt.Println(cyan + "  dir <folder>            " + reset + "— enter folder")
	fmt.Println(cyan + "  path                    " + reset + "— show current directory")
	fmt.Println(cyan + "  newd <name>             " + reset + "— create directory")
	fmt.Println(cyan + "  newf <file>             " + reset + "— create empty file")
	fmt.Println(cyan + "  write <file> <text>     " + reset + "— write to file")
	fmt.Println(cyan + "  read <file>             " + reset + "— display file")
	fmt.Println(cyan + "  del <name>              " + reset + "— delete file or directory")
	fmt.Println(cyan + "  echo <text>             " + reset + "— print text")
	fmt.Println(cyan + "  cls                     " + reset + "— clear screen")
	fmt.Println(cyan + "  exit                    " + reset + "— close shell")

	fmt.Println()
}