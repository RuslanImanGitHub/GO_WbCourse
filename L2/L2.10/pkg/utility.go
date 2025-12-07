package pkg

import (
	"fmt"
	"strings"
	"unicode"
)

func Unique(data []string) []string {
	exist := make(map[string]bool)
	unique := make([]string, 0)
	for _, lineval := range data {
		key := fmt.Sprintf("%v", lineval)
		if !exist[key] {
			exist[key] = true
			unique = append(unique, lineval)
		}
	}
	return unique
}

func TrimTrailingBlanks(data []string) []string {
	result := make([]string, len(data))
	for _, line := range data {
		result = append(result, strings.TrimRightFunc(line, unicode.IsSpace))
	}
	return result
}

func IsSorted(data []string, config SortConfig) (bool, error) {
	sorted := true

	for i:= 0; i < len(data)-1; i++{
		a, err := getColumn(data[i], config.Column, config.Delimiter)
		if err != nil {
			return false, err
		}
		b, err := getColumn(data[i+1], config.Column, config.Delimiter)
		if err != nil {
			return false, err
		}

		if config.IsNumeric {
			sorted, err = compareNumerics(a, b, config.IsReverse)
			if err != nil {
				return false, err
			}
		} else if config.IsMonth {
			sorted, err = compareMonth(a, b, config.IsReverse)
			if err != nil {
				return false, err
			}
		} else if config.IsSuffixEnabled {
			sorted, err = compareSuffix(a, b, config.IsReverse)
			if err != nil {
				return false, err
			}
		} else {
			if config.IsReverse{
				sorted = a < b
			} else {
				sorted = a >= b
			}
		}

		if !sorted {
			return false, nil
		}
	}
	return sorted, nil
}

