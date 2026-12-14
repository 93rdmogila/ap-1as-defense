package isbn

// Clean returns s with all spaces and hyphens removed.
func Clean(s string) string {
	newString := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '-' {
			newString = append(newString, s[i])
		}
	}
	return string(newString)
}

// Valid10 reports whether s is a valid ISBN-10 identifier after ignoring
// spaces and hyphens.
func Valid10(s string) bool {
	newString := Clean(s)
	if len(newString) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		if digitInRange(newString[i]) {
			sum += int(newString[i]-'0') * (10 - i)
		} else {
			return false
		}
	}
	if digitInRange(newString[9]) {
		sum += int(newString[9] - '0')
	} else if newString[9] == 'x' || newString[9] == 'X' {
		sum += 10
	} else {
		return false
	}
	return sum%11 == 0
}

// CheckDigit computes the ISBN-10 check character ('0'-'9' or 'X') for the
// first nine digits of first9. It returns (0, false) if cleaning first9 does
// not produce exactly nine ASCII digits.
func CheckDigit(first9 string) (byte, bool) {
	new9 := Clean(first9)
	if len(new9) != 9 {
		return '0', false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		if digitInRange(new9[i]) {
			sum += int(new9[i]-'0') * (10 - i)
		} else {
			return '0', false
		}
	}
	rem := sum % 11
	needed := 11 - rem
	if rem == 0 {
		return '0', true
	} else if needed == 10 {
		return 'X', true
	} else {
		return byte('0' + needed), true
	}
}

// digitInRange reports whether value is an ASCII digit from '0' to '9'.
func digitInRange(value byte) bool {
	return value >= '0' && value <= '9'
}
