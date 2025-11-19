package group

import (
	"strings"
	"unicode"
)

func NormalizeString(input string) string {
	input = strings.ToLower(input)

	replacer := strings.NewReplacer("-", "_", "", ".", ":", ",", "/", " ")
	replacer.Replace(input)

	result := make([]rune, 0, len(input))

	for _, ch := range input {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			result = append(result, ch)
		}
	}

	return string(result)
}