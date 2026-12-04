package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertEncoding(str string) (string, error) {
	str = strings.TrimSpace(str)
	if len(str) == 0 {
		return "", errors.New("file is empty")
	}
	if strings.HasPrefix(str, ".") || strings.HasPrefix(str, "-") {
		return morse.ToText(str), nil
	}
	return morse.ToMorse(str), nil
}
