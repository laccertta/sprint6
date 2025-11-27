package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input")

func DetectAndConvert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", ErrEmptyInput
	}

	if isMorse(input) {
		out := morse.ToText(input)
		return out, nil
	}

	out := morse.ToMorse(input)
	return out, nil
}

func isMorse(s string) bool {
	for _, r := range s {
		if r != '.' && r != '-' && r != ' ' && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}