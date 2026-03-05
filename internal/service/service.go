package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// DetectAndConvert определет и конвертирует входщие данные
func DetectAndConvert(i string) (string, error) {
	s := strings.TrimSpace(i)
	if s == "" {
		return "", errors.New("empty")
	}

	isMorse := strings.ContainsAny(s, ".-") && strings.Trim(s, ".- ") == ""

	if isMorse {
		return morse.ToText(s), nil
	}
	return morse.ToMorse(s), nil
}
