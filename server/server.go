package server

import (
	"net/http"
	"os"
	"strings"
)

func list_files(w http.ResponseWriter, req *http.Request) {
    var output string

    filepath := "./packages/" + req.Header.Get("X-Os") + "/"

    // Read files
    entries, err := os.ReadDir(filepath)
    if err != nil {
        http.Error(w, "unable to read directory", http.StatusInternalServerError)
    }

    for _, entry := range entries {
        output += entry.Name() + "\n"
    }

    w.Write([]byte(output))
}

func send_package(w http.ResponseWriter, req *http.Request) {
    package_name := strings.TrimPrefix(req.URL.Path, "/packages/")

    filepath := "./packages/" + req.Header.Get("X-Os") + "/" + package_name

    http.ServeFile(w, req, filepath)
}

func check_hash(w http.ResponseWriter, req *http.Request) {
    var output string
    filepath := "./packages/" + req.Header.Get("X-Os") + "/" + req.Header.Get("package_name")

    // TODO: add checksum checking
}

func main() {
    http.HandleFunc("/packages/", send_package)
    http.HandleFunc("/list/", list_files)
    http.HandleFunc("/hash/", check_hash)

    http.ListenAndServe(":1328", nil)
}