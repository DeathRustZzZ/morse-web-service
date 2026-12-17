package handlers

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Index отдаёт страницу с формой загрузки.
func Index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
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

	// У каждого запроса своя папка, поэтому одинаковые имена файлов не конфликтуют.
	outputDir, err := os.MkdirTemp("", "morse-")
	if err != nil {
		http.Error(w, "Не удалось создать временную папку", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(outputDir) // Удаляем файл и папку после завершения обработчика.

	outputName := "converted" + filepath.Ext(header.Filename)
	outputPath := filepath.Join(outputDir, outputName)
	if err := os.WriteFile(outputPath, []byte(converted), 0600); err != nil {
		http.Error(w, "Не удалось сохранить результат", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
		"filename": outputName,
	}))
	http.ServeFile(w, r, outputPath)
}
