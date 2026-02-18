package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func Root(w http.ResponseWriter, r *http.Request, logs *log.Logger) {
	f, err := os.Open("index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		logs.Println(err)
		return
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		logs.Println(err)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(data) // есть ли смысл обрабатывать?
}

func Upload(w http.ResponseWriter, r *http.Request, logs *log.Logger) {
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, "cannot parse form", http.StatusBadRequest)
		logs.Println(err)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "cannot get file", http.StatusBadRequest)
		logs.Println(err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "cannot read file", http.StatusBadRequest)
		logs.Println(err)
		return
	}

	convertedData := []byte(service.Convert(string(data)))

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}

	tempFile, err := os.Create(time.Now().Format("2006-01-02 15-04-05") + ext)
	if err == nil { // для пользователя не должно быть критично
		defer tempFile.Close()
		tempFile.Write(convertedData)
	}

	w.WriteHeader(http.StatusOK)
	w.Write(convertedData)
}
