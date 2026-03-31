package service

import (
	"errors"
	"strings"

	"go1fl-sprint6-final/pkg/morse"
)

func Convert(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errors.New("empty input")
	}

	if isMorse(text) {
		result := morse.ToText(text)
		if result == "" {
			return "", errors.New("failed to convert morse to text")
		}
		return result, nil
	}

	result := morse.ToMorse(text)
	if result == "" {
		return "", errors.New("failed to convert text to morse")
	}

	return result, nil
}

func isMorse(text string) bool {
	for _, ch := range text {
		if ch != '.' && ch != '-' && ch != ' ' {
			return false
		}
	}
	return true
}
