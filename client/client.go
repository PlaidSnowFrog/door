package client

import "os"

type command struct {
	page 		 string
	package_name string
}

func main() {
	var cmd command

	// Handle Arguments
	args := os.Args[1:]

	for idx, arg := range args {
		if arg == "-i" {
			cmd.page = "/packages/"
			cmd.package_name = args[idx+1]
		} else if arg == "-l" {
			cmd.page = "/list/"
			cmd.package_name = ""
		}
	}
}