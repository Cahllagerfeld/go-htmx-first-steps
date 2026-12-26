package server

import "strings"

// normalizeISBN removes the hyphens and spaces ISBNs are printed with.
func normalizeISBN(s string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(s))
}

// validISBN checks the length and the check digit of a normalized ISBN.
func validISBN(isbn string) bool {
	sum := 0
	for i, r := range isbn {
		digit := int(r - '0')
		if r == 'X' && len(isbn) == 10 && i == 9 {
			digit = 10
		} else if r < '0' || r > '9' {
			return false
		}

		switch {
		case len(isbn) == 10:
			sum += digit * (10 - i)
		case i%2 == 0:
			sum += digit
		default:
			sum += digit * 3
		}
	}

	switch len(isbn) {
	case 10:
		return sum%11 == 0
	case 13:
		return sum%10 == 0
	}
	return false
}
