package pkg

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
)

func parseNumeric(s string) (float64, error) {
	num, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return num, nil
}

func parseMonth(s string) (int, error) {
	num, err := monthToNumber(s)
	if err != nil {
		return 0, err
	}
	return num, nil
}

func parseSuffix(s string) (float64, error) {
	number, suffix := make([]rune, 0), make([]rune, 0)
	for _, r := range s {
		if unicode.IsDigit(r) {
			number = append(number, r)
		} else {
			suffix = append(suffix, r)
		}
	}
	num, err := parseNumeric(string(number)); 
	if err != nil {
		return 0, err
	}
	suf, err := suffixToNumber(string(suffix))
	if err != nil {
		return 0, err
	}
	return num * suf, nil
}

func suffixToNumber(s string) (float64, error) {
	suffixes := map[string]float64 {
		"p": math.Pow10(-12), //piko
		"n": math.Pow10(-9), //nano
		"mu": math.Pow10(-6), //micro
		"m": math.Pow10(-3), //milli
		"c": math.Pow10(-2), //santi
		"d": math.Pow10(-1), //deci
		"da": math.Pow10(1), //deca
		"h": math.Pow10(2), //hecto
		"k": math.Pow10(3), //kilo
		"M": math.Pow10(6), //mega
		"G": math.Pow10(9), //giga
		"T": math.Pow10(12), //tera
	}
	if num, exists := suffixes[strings.ToLower(s)]; exists {
		return num, nil
	}
	return 0, errors.New("unsupported suffix name, please refer to ISO suffix names")
}

func monthToNumber(monthName string) (int, error) {
	months := map[string]int {
		"jan": 1, "feb": 2, "mar": 3, "apr": 4,
		"may": 5, "jun": 6, "jul": 7, "aug": 8,
		"sep": 9, "oct": 10, "nov": 11, "dec": 12,
	}
	if num, exists := months[strings.ToLower(monthName)]; exists {
		return num, nil
	}
	return 0, errors.New("unsupported month name, please use short month names(3 letter)")
}