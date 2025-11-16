package grep

import (
	"bufio"
	"os"
)

func ReadFromStdin() []string {
	return bufioReadToSlice(os.Stdin)
}

func ReadFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return bufioReadToSlice(file), nil
}

func bufioReadToSlice(source *os.File) (result []string) {
	scanner := bufio.NewScanner(source)
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}
	return result
}