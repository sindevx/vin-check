package services

import (
	"fmt"
	"strings"
	"unicode"
)

var translitMap = map[rune]int{
	'A': 1, 'B': 2, 'C': 3, 'D': 4, 'E': 5, 'F': 6, 'G': 7, 'H': 8,
	'J': 1, 'K': 2, 'L': 3, 'M': 4, 'N': 5, 'P': 7, 'R': 9,
	'S': 2, 'T': 3, 'U': 4, 'V': 5, 'W': 6, 'X': 7, 'Y': 8, 'Z': 9,
	'0': 0, '1': 1, '2': 2, '3': 3, '4': 4,
	'5': 5, '6': 6, '7': 7, '8': 8, '9': 9,
}

var positionWeights = []int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}

// VINValidation result
type VINValidation struct {
	NormalizedVIN string
	WMI           string // positions 1-3
	VDS           string // positions 4-9
	VIS           string // positions 10-17
	ModelYear     string
	Valid         bool
	ErrorCode     string
	ErrorMessage  string
}

// ValidateVIN normalizes and validates a VIN string
func ValidateVIN(raw string) VINValidation {
	// Normalize: uppercase, strip spaces/dashes
	vin := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}
		return unicode.ToUpper(r)
	}, raw)

	if len(vin) < 17 {
		return VINValidation{ErrorCode: "TOO_SHORT",
			ErrorMessage: fmt.Sprintf("VIN must be 17 characters, got %d", len(vin))}
	}
	if len(vin) > 17 {
		return VINValidation{ErrorCode: "TOO_LONG",
			ErrorMessage: fmt.Sprintf("VIN must be 17 characters, got %d", len(vin))}
	}

	// Check forbidden characters: I, O, Q
	for i, ch := range vin {
		if ch == 'I' || ch == 'O' || ch == 'Q' {
			return VINValidation{ErrorCode: "INVALID_CHARACTER",
				ErrorMessage: fmt.Sprintf("VIN contains invalid character '%c' at position %d (I, O, Q not allowed)", ch, i+1)}
		}
	}

	// Determine if check digit validation applies (North American VINs only)
	wmi := vin[:3]
	needsCheckDigit := isNorthAmericanWMI(wmi)

	if needsCheckDigit {
		if err := validateCheckDigit(vin); err != nil {
			return VINValidation{ErrorCode: "CHECK_DIGIT_MISMATCH", ErrorMessage: err.Error()}
		}
	}

	return VINValidation{
		NormalizedVIN: vin,
		WMI:           wmi,
		VDS:           vin[3:9],
		VIS:           vin[9:],
		ModelYear:     decodeModelYear(rune(vin[9])),
		Valid:          true,
	}
}

func validateCheckDigit(vin string) error {
	sum := 0
	for i, ch := range vin {
		val, ok := translitMap[ch]
		if !ok {
			return fmt.Errorf("unknown character '%c' at position %d", ch, i+1)
		}
		sum += val * positionWeights[i]
	}

	remainder := sum % 11
	var expected string
	if remainder == 10 {
		expected = "X"
	} else {
		expected = fmt.Sprintf("%d", remainder)
	}

	checkChar := string(vin[8])
	if checkChar != expected {
		return fmt.Errorf("check digit mismatch: got '%s', expected '%s' — VIN may be mistyped or tampered", checkChar, expected)
	}
	return nil
}

// isNorthAmericanWMI returns true for US, Canada, Mexico origin VINs
func isNorthAmericanWMI(wmi string) bool {
	if len(wmi) == 0 {
		return false
	}
	ch := wmi[0]
	// 1-5: USA, 2: Canada, 3: Mexico
	return ch >= '1' && ch <= '5'
}

var modelYearMap = map[rune]string{
	'A': "1980", 'B': "1981", 'C': "1982", 'D': "1983", 'E': "1984",
	'F': "1985", 'G': "1986", 'H': "1987", 'J': "1988", 'K': "1989",
	'L': "1990", 'M': "1991", 'N': "1992", 'P': "1993", 'R': "1994",
	'S': "1995", 'T': "1996", 'V': "1997", 'W': "1998", 'X': "1999",
	'Y': "2000", '1': "2001", '2': "2002", '3': "2003", '4': "2004",
	'5': "2005", '6': "2006", '7': "2007", '8': "2008", '9': "2009",
	// 2010+ repeats cycle
}

var modelYearMap2 = map[rune]string{
	'A': "2010", 'B': "2011", 'C': "2012", 'D': "2013", 'E': "2014",
	'F': "2015", 'G': "2016", 'H': "2017", 'J': "2018", 'K': "2019",
	'L': "2020", 'M': "2021", 'N': "2022", 'P': "2023", 'R': "2024",
	'S': "2025", 'T': "2026",
}

func decodeModelYear(ch rune) string {
	// Prefer 2010+ cycle since most current vehicles
	if y, ok := modelYearMap2[ch]; ok {
		return y
	}
	if y, ok := modelYearMap[ch]; ok {
		return y
	}
	return ""
}
