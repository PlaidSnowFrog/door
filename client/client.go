package client

import (
	"crypto/sha256"
	"encoding/base64"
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

func check_hash(package_name string) bool { // True -> same hash; False -> diff. hash
	// Handle Request
	client := &http.Client{}

	req, err := http.NewRequest("GET", get_server_address(), strings.NewReader("/hash/"))
	if err != nil {
		log.Fatal("Couldn't create request: ", err)
	}
	req.Header.Add("X-Os", os.Getenv("GOOS"))
	req.Header.Add("package_name", package_name)

	switch os.Getenv("GOOS") {
	case "Windows":
		f, err := os.Open(`C:\Program Files\MyPackageManager\` + package_name)
		if err != nil {
			log.Fatal("Failed to open file: ", err)
		}

		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
    	log.Fatal(err)
  	}

  	sum := h.Sum(nil)
  	req.Body = io.NopCloser(strings.NewReader(base64.StdEncoding.EncodeToString(sum)))
		
		defer f.Close()
	default: // Unix-based or unsupported OS
		f, err := os.Open("/usr/local/bin/" + package_name)
		if err != nil {
			log.Fatal("Failed to open file: ", err)
		}

		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
    	log.Fatal(err)
  	}

  	sum := h.Sum(nil)
  	req.Body = io.NopCloser(strings.NewReader(base64.StdEncoding.EncodeToString(sum)))
		
		defer f.Close()
	}


	resp, err := client.Do(req)
	if err != nil {
		log.Panicln("Couldn't do request: ", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Panicln("Couldn't read body: ", err)
	}

	if string(body) == "match" {
		return true
	} else {
		return false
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

		if !check_hash(resp.Header.Get("package_name")) {
			os.Remove(`C:\Program Files\MyPackageManager\` + resp.Header.Get("package_name"))
		}

		defer f.Close()
	default: // Unix-based or unsupported OS
		f, err := os.Open("/usr/local/bin/" + resp.Header.Get("package_name"))
		if err != nil {
			log.Panicln("Failed to open file: ", err)
		}

		f.Write(data)

		if !check_hash(resp.Header.Get("package_name")) {
			os.Remove("/usr/local/bin/" + resp.Header.Get("package_name"))
		}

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