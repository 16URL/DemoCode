import (
	"regexp"
	"unicode"
)

func isValidPassword(password string) bool {
	// Напишите здесь свой код
	point1 := false
	point2 := false
	point3 := false
	point4 := false
	point5 := false
	point6 := false
	var cleaned2 []rune
	for _, r := range password {
		if unicode.IsLetter(r) {
			cleaned2 = append(cleaned2, unicode.ToLower(r))
		}
	}
	language, _ := regexp.MatchString("^[a-zA-Z]+$", string(cleaned2))
	if language == true {
		point1 = true
	}

	for _, r := range password {
		if unicode.IsDigit(r) {
			point2 = true
		}
	}
	if strings.ContainsAny(password, "_%#") {
		point3 = true
	}
	if len(password) >= 8 {
		point4 = true
	}
	for _, s := range password {
		if unicode.IsUpper(s) {
			point5 = true
		}
	}
	var cleaned []rune
	for _, r := range password {
		cleaned = append(cleaned, unicode.ToLower(r))
	}

	n := len(cleaned)
	for i := 0; i < n/2; i++ {
		if cleaned[i] != cleaned[n-1-i] {
			point6 = true
		}
	}
	if point1 == true && point2 == true && point3 == true && point4 == true && point5 == true && point6 == true {
		return true
	}
	return false
}
