package service

import (
	"errors"
	"fmt"
	"strings"
)

var ErrEmptyInput = errors.New("пустой ввод")

func Convert(input string) (string, error) {
	trimmedInput := strings.TrimSpace(input)

	if trimmedInput == "" {
		return "", ErrEmptyInput
	}

	if strings.Trim(trimmedInput, ".- ") == "" {
		fmt.Println("Морзе")
	} else {
		fmt.Println("Текст")
	}
}
