package grep

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func Grep(data []string, pattern string, config GrepConfig) []string {
	result := make([]string, 0)
	matches := make([]bool, len(data))
	for i, line := range data {
		if !matches[i] {
			matches[i] = isMatch(line, pattern, config)
			if config.AfterContext != 0 {
				for  j := i ; j < i + config.AfterContext; j++ {
					if j < len(data) {
						matches[j] = true
					}
				}
			}
			if config.BeforeContext != 0 {
				for  j := i ; j > i - config.AfterContext; j-- {
					if j > 0 {
						matches[j] = true
					}
				}
			}
		}
	}

	if config.Count {
		result = append(result, strconv.Itoa(countMatches(matches)))
		return result
	}

	// Form display slice
	for i, val := range data {
		if matches[i] {
			var resLine string
			if config.LineNumber {
				resLine += fmt.Sprint(i, " ")
			}
			resLine += val
			result = append(result, resLine)
		}
	}
	return result
}

func isMatch(line string, pattern string, config GrepConfig) (match bool) {
	if config.IgnoreCase {
		line = strings.ToLower(line)
		pattern = strings.ToLower(pattern)
	}

	if config.FixedString {
		match = strings.Contains(line, pattern)
	} else {
		reg := regexp.MustCompile(pattern)
		match = reg.MatchString(line)
	}
	
	if config.InvertMatch {
		match = !match
	}
	return match
}

func countMatches(matches []bool) int {
	count := 0
	for i := range matches {
		if matches[i] {
			count++
		}
	}
	return count
}