package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(str string) bool {

	if str == "" {
		return false
	}
	modStr := strings.ReplaceAll(str, " ", "")

	for _, v := range modStr {
		if v != '.' && v != '-' {
			return false
		}
	}
	return true
}

func ConverterTextOrMorse(inputData string) (string, error) {

	if inputData == "" {
		return "", errors.New("input data is empty")
	}

	if isMorse(inputData) {
		return morse.ToText(inputData), nil
	} else {
		return morse.ToMorse(inputData), nil
	}
}
