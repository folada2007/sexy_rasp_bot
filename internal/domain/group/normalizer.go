package group

import (
	"fmt"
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

func NormalizePairAndNumber(pair, number int) float64 {
	if number == 0 {
		return float64(pair)
	}

	return float64(pair) + float64(number)/10.0
}

func FormatFloat(f float64) string {
	return fmt.Sprintf("%g", f)
}
