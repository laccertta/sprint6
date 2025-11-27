package handlers

import (
	"io"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandlerIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func HandlerUpload(w http.ResponseWriter, r *http.Request) {
	
	r.ParseMultipartForm(5 << 20)

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка при получении файла: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := service.DetectAndConvert(string(data))
	if err != nil {
		http.Error(w, "Ошибка при конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	outputName := fmt.Sprintf("output_%d%s", time.Now().UTC().UnixNano(), ext)

	if err := os.WriteFile(outputName, []byte(result), 0644); err != nil {
		http.Error(w, "Ошибка при записи файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
