package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func MainHandler(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("./index.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t read index.html: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t write response: %v", err), http.StatusInternalServerError)
		return
	}
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.ParseMultipartForm(10 << 20)

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error when receiving the file: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t read file: %v", err), http.StatusInternalServerError)
		return
	}

	convert, err := service.ConverterTextOrMorse(string(data))
	if err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t convert data: %v", err), http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	newFile := time.Now().UTC().Format("2006-01-02T15-04-05") + ext

	outFile, err := os.Create(newFile)

	if err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t created file: %v", err), http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err = outFile.WriteString(convert); err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t write file: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err = w.Write([]byte(convert)); err != nil {
		http.Error(w, fmt.Sprintf("Couldn`t write response: %v", err), http.StatusInternalServerError)
		return
	}
}
