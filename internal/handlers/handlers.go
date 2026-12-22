package handlers

import (
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handler struct {
	Logger *log.Logger
}

// Index отдаёт страницу с формой загрузки.
func (h Handler) Index(w http.ResponseWriter, r *http.Request) {
	page, err := os.ReadFile("index.html")
	if err != nil {
		h.Logger.Printf("GET /: чтение index.html: %v", err)
		http.Error(w, "Не удалось прочитать index.html", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write(page); err != nil {
		h.Logger.Printf("GET /: отправка страницы: %v", err)
	}
}

// Upload конвертирует файл из поля формы myFile и отдаёт результат на скачивание.
func (h Handler) Upload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("myFile")
	if err != nil {
		h.Logger.Printf("POST /upload: получение поля myFile: %v", err)
		http.Error(w, "Не удалось получить файл", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		h.Logger.Printf("POST /upload: чтение файла %q: %v", header.Filename, err)
		http.Error(w, "Не удалось прочитать файл", http.StatusInternalServerError)
		return
	}

	converted, err := service.Convert(string(data))
	if err != nil {
		h.Logger.Printf("POST /upload: конвертация файла %q: %v", header.Filename, err)
		http.Error(w, "Не удалось преобразовать содержимое файла", http.StatusInternalServerError)
		return
	}

	// Результат остаётся в рабочей папке сервера после скачивания.
	timestamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	outputName := "converted-" + timestamp + filepath.Ext(header.Filename)
	if err := os.WriteFile(outputName, []byte(converted), 0600); err != nil {
		h.Logger.Printf("POST /upload: сохранение файла %q: %v", outputName, err)
		http.Error(w, "Не удалось сохранить результат", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": outputName,
	}))
	if _, err := io.WriteString(w, converted); err != nil {
		h.Logger.Printf("POST /upload: отправка файла %q: %v", outputName, err)
		return
	}
	h.Logger.Printf("POST /upload: файл %q преобразован в %q (%d → %d байт)", header.Filename, outputName, len(data), len(converted))
}
