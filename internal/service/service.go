package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(text string) bool {
	for _, ch := range []rune(text) {
		switch ch {
		case '-', '.', ' ', '\n', '\t', '\r':
		default:
			return false
		}
	}
	return true
}

func Convert(text string) string {
	if isMorse(text) {
		return morse.ToText(text)
	}
	return morse.ToMorse(text)
}
