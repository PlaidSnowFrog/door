package server

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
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
	filepath := "./packages/" + req.Header.Get("X-Os") + "/" + req.Header.Get("package_name")

	f, err := os.Open(filepath)
	if err != nil {
		http.Error(w, "failed to open file", http.StatusInternalServerError)
	}

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		http.Error(w, "failed to hash file", http.StatusInternalServerError)
	}

	sum := h.Sum(nil)
	if req.Body == io.NopCloser(strings.NewReader(base64.StdEncoding.EncodeToString(sum))) {
        w.Write([]byte("match"))
    } else {
        w.Write([]byte("diff"))
    }
}

func main() {
	http.HandleFunc("/packages/", send_package)
	http.HandleFunc("/list/", list_files)
	http.HandleFunc("/hash/", check_hash)

	http.ListenAndServe(":1328", nil)
}
