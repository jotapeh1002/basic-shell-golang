package main

import (
	"fmt"
)

var command = map[string]func([]string){
	"nav":       cmdNav,
	"path":      cmdPath,
	"dir":       cmdDir,
	"newd":    	 cmdNewD,
	"del":   	 cmdDel,
	"read":      cmdRead,
	"newf":      cmdNewF,
	"write":     cmdWrite,
	"echo":      cmdEcho,
	"cls":       cmdCls,
	"help":      cmdHelp,
	"exit":      cmdExit,
}

func execute(args []string) {
	if len(args) == 0 {
		return
	}

	if cmd, ok := command[args[0]]; ok {
		cmd(args)
		return
	} else {
		fmt.Printf("Unknown command: %s\n", args[0])
	}
}
