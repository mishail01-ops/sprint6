package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func IsValidMorse(s string) bool {
	tokens := strings.Fields(s)
	if len(tokens) == 0 {
		return false
	}
	for _, token := range tokens {
		if morse.MorseToRune(token) == 0 {
			return false
		}
	}
	return true
}

func newConverter(handler morse.ErrorHandler) morse.Converter {
	return morse.NewConverter(
		morse.DefaultMorse,
		morse.WithHandler(handler),
		morse.WithCharSeparator(" "),
		morse.WithWordSeparator("   "),
		morse.WithLowercaseHandling(true),
		morse.WithTrailingSeparator(false),
	)
}

func MorseDecoder(s string) (string, error) {
	// Ошибка №1 — пустая строка
	if strings.TrimSpace(s) == "" {
		return "", errors.New("empty input string")
	}

	// Ошибки №2 и №3 — неизвестный символ при конвертации
	var encErr error
	conv := newConverter(func(err error) string {
		if encErr == nil {
			encErr = err
		}
		return ""
	})

	if IsValidMorse(s) {
		return conv.ToText(s), encErr // морзе → текст
	}
	return conv.ToMorse(s), encErr // текст → морзе
}
