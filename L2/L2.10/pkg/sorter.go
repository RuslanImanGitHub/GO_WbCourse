package pkg

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
)

func getColumn(s string, col int, delimiter string) (string, error) {
	if col <= 0 {
		return "", errors.New("column number must be more than 0")
	}

	sArr := strings.Split(s, delimiter)
	if col > len(sArr) {
		return "", errors.New("column number must be less than number of columns")
	}
	return sArr[col - 1], nil
}

func Sort(data []string, config SortConfig) []string {
	result := make ([]string, len(data))
	copy(result, data)

	if config.IsIgnoreTrailingBlanks {
		result = TrimTrailingBlanks(data)
	}
	if config.IsSortedCheck {
		sorted, err := IsSorted(data, config)
		if err != nil {
			log.Print(err.Error())
		}
		if sorted {
			fmt.Println("Data is sorted")
			return data
		} else {
			fmt.Println("Data is NOT sorted")
		}
	}

	sort.Slice(result, func(i, j int) bool {
		a, _ := getColumn(result[i], config.Column, config.Delimiter)
		b, _ := getColumn(result[j], config.Column, config.Delimiter)
		
		if config.IsNumeric {
			res, err := compareNumerics(a, b, config.IsReverse)
			if err != nil {
				log.Print(err.Error())
				return false
			}
			return res
		}
		if config.IsMonth {
			res, err := compareMonth(a, b, config.IsReverse)
			if err != nil {
				log.Print(err.Error())
				return false
			}
			return res
		}
		if config.IsSuffixEnabled {
			res, err := compareSuffix(a, b, config.IsReverse)
			if err != nil {
				log.Print(err.Error())
				return false
			}
			return res
		}

		if config.IsReverse {
			return a < b
		}
		return a > b
	})

	if config.IsUnique {
		result = Unique(result)
	}
	return result
}