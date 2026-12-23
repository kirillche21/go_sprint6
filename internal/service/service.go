package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(in string) (string, error) {
	var convertedString string

	if isMorse(in) {
		convertedString = morse.ToText(in)
	} else {
		convertedString = morse.ToMorse(in)
	}

	if convertedString == "" {
		return "", fmt.Errorf("ошибка преобразования %v", in)
	}

	return convertedString, nil
}

func isMorse(m string) bool {
	return strings.Trim(m, ".- \t\r\n") == ""
}
