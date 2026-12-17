package handlers

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Index отдаёт страницу с формой загрузки.
func Index(w http.ResponseWriter, r *http.Request) {
	page, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "Не удалось прочитать index.html", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

// Upload конвертирует файл из поля формы myFile и отдаёт результат на скачивание.
func Upload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Не удалось получить файл", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Не удалось прочитать файл", http.StatusInternalServerError)
		return
	}

	converted, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, "Не удалось преобразовать содержимое файла", http.StatusInternalServerError)
		return
	}

	// Результат остаётся в рабочей папке сервера после скачивания.
	timestamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	outputName := "converted-" + timestamp + filepath.Ext(header.Filename)
	if err := os.WriteFile(outputName, []byte(converted), 0600); err != nil {
		http.Error(w, "Не удалось сохранить результат", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": outputName,
	}))
	io.WriteString(w, converted)
}
