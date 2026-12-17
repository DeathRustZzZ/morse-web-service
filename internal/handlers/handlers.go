package handlers

import (
	"io"
	"net/http"
)

func Index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func Upload(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Не удалось получить файл", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Преобразование содержимого будет добавлено следующим шагом.
	if _, err := io.ReadAll(file); err != nil {
		http.Error(w, "Не удалось прочитать файл", http.StatusInternalServerError)
		return
	}
}
