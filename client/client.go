package client

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type command struct {
	page 		 string
	package_name string
}

func get_server_address() string {
	return os.Getenv("DOOR_ADDRESS"); 
}

func check_hash() bool { // True -> same hash; False -> diff. hash
	// Handle Request
	client := &http.Client{}

	req, err := http.NewRequest("GET", get_server_address(), ) // TODO: add serverside checking of hashes
	if err != nil {
		log.Panicln("Couldn't create request: ", err)
	}
	req.Header.Add("X-Os", os.Getenv("GOOS"))


	resp, err := client.Do(req)
	if err != nil {
		log.Println("Coulnd't do request: ", err)
	}

}

func download_file(command io.Reader) {
	// Handle Request
	client := &http.Client{}

	req, err := http.NewRequest("GET", get_server_address(), command)
	if err != nil {
		log.Panicln("Couldn't create request: ", err)
	}
	req.Header.Add("X-Os", os.Getenv("GOOS"))


	resp, err := client.Do(req)
	if err != nil {
		log.Println("Coulnd't do request: ", err)
	}

	// Install file
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Couldn't read response data: ", err)
	}

	// file writing like this is dangerous and should
	// check integrity through hashes first,
	// this is only an early implementation

	switch os.Getenv("GOOS") {
	case "Windows":
		f, err := os.Open(`C:\Program Files\MyPackageManager\` + resp.Header.Get("package_name"))
		if err != nil {
			log.Panicln("Failed to open file: ", err)
		}

		f.Write(data)
		defer f.Close()
	default: // Unix-based or unsupported OS
		f, err := os.Open("/usr/local/bin/" + resp.Header.Get("package_name"))
		if err != nil {
			log.Panicln("Failed to open file: ", err)
		}

		f.Write(data)
		defer f.Close()
	}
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

	full_command := strings.NewReader(cmd.page + cmd.package_name)

	download_file(full_command)
}