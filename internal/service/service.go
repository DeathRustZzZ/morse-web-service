package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("пустой ввод")

// Convert выбирает направление перевода по содержимому строки.
func Convert(input string) (string, error) {
	trimmedInput := strings.TrimSpace(input)

	if trimmedInput == "" {
		return "", ErrEmptyInput
	}

	// Строку из точек, тире и пробелов считаем кодом Морзе.
	var result string
	if strings.Trim(trimmedInput, ".- ") == "" {
		result = morse.ToText(trimmedInput)
	} else {
		result = morse.ToMorse(trimmedInput)
	}

	return result, nil
}
