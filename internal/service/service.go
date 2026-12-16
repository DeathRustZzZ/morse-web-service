package service

import (
	"fmt"
	"strings"
)

func Convert(input string) (string, error) {
	trimmedInput := strings.TrimSpace(input)

	if trimmedInput == "" {
		fmt.Println("Пустой ввод")
	}

	if strings.Trim(trimmedInput, ".- ") == "" {
		fmt.Println("Морзе")
	} else {
		fmt.Println("Текст")
	}
}
