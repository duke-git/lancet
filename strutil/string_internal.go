package strutil

import (
	"unicode"
	"unicode/utf8"
)

func splitIntoStrings(s string, upperCase bool) []string {
	var runes [][]rune
	lastCharType := 0
	charType := 0

	// split into fields based on type of unicode character
	for _, r := range s {
		switch true {
		case isLower(r):
			charType = 1
		case isUpper(r):
			charType = 2
		case isDigit(r):
			charType = 3
		case unicode.IsLetter(r):
			charType = 4
		default:
			charType = 5
		}

		if charType == lastCharType {
			runes[len(runes)-1] = append(runes[len(runes)-1], r)
		} else {
			runes = append(runes, []rune{r})
		}
		lastCharType = charType
	}

	for i := 0; i < len(runes)-1; i++ {
		if isUpper(runes[i][0]) && isLower(runes[i+1][0]) {
			length := len(runes[i]) - 1
			temp := runes[i][length]
			runes[i+1] = append([]rune{temp}, runes[i+1]...)
			runes[i] = runes[i][:length]
		}
	}

	// filter all none letters and none digit
	var result []string
	for _, rs := range runes {
		if len(rs) > 0 && (unicode.IsLetter(rs[0]) || isDigit(rs[0])) {
			if upperCase {
				result = append(result, string(toUpperAll(rs)))
			} else {
				result = append(result, string(toLowerAll(rs)))
			}
		}
	}

	return result
}

// isDigit checks if a character is digit ('0' to '9')
func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// isLower checks if a character is a lower case letter
func isLower(r rune) bool {
	return unicode.IsLower(r)
}

// isUpper checks if a character is an upper case letter
func isUpper(r rune) bool {
	return unicode.IsUpper(r)
}

// toLower converts a character to its lower case
func toLower(r rune) rune {
	return unicode.ToLower(r)
}

// toLowerAll converts characters to their lower case
func toLowerAll(rs []rune) []rune {
	for i := range rs {
		rs[i] = toLower(rs[i])
	}
	return rs
}

// toUpper converts a character to its upper case
func toUpper(r rune) rune {
	return unicode.ToUpper(r)
}

// toUpperAll converts characters to their upper case
func toUpperAll(rs []rune) []rune {
	for i := range rs {
		rs[i] = toUpper(rs[i])
	}
	return rs
}

// padWithPosition pads string
func padAtPosition(str string, length int, padStr string, position int) string {
	strLen := utf8.RuneCountInString(str)
	if strLen >= length {
		return str
	}

	if padStr == "" {
		padStr = " "
	}

	totalPad := length - strLen
	startPad := 0

	if position == 0 {
		startPad = totalPad / 2
	} else if position == 1 {
		startPad = totalPad
	} else if position == 2 {
		startPad = 0
	}
	endPad := totalPad - startPad

	padRunes := []rune(padStr)
	repeatPad := func(n int) string {
		out := make([]rune, n)
		for i := range out {
			out[i] = padRunes[i%len(padRunes)]
		}
		return string(out)
	}

	left := repeatPad(startPad)
	right := repeatPad(endPad)

	return left + str + right
}

// isLetter checks r is a letter but not CJK character.
func isLetter(r rune) bool {
	if !unicode.IsLetter(r) {
		return false
	}

	switch {
	// cjk char: /[\u3040-\u30ff\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff\uff66-\uff9f]/

	// hiragana and katakana (Japanese only)
	case r >= '\u3034' && r <= '\u30ff':
		return false

	// CJK unified ideographs extension A (Chinese, Japanese, and Korean)
	case r >= '\u3400' && r <= '\u4dbf':
		return false

	// CJK unified ideographs (Chinese, Japanese, and Korean)
	case r >= '\u4e00' && r <= '\u9fff':
		return false

	// CJK compatibility ideographs (Chinese, Japanese, and Korean)
	case r >= '\uf900' && r <= '\ufaff':
		return false

	// half-width katakana (Japanese only)
	case r >= '\uff66' && r <= '\uff9f':
		return false
	}

	return true
}
