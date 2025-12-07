/*
Реализовать упрощённый аналог UNIX-утилиты sort (сортировка строк).

Программа должна читать строки (из файла или STDIN) и выводить их отсортированными.

Обязательные флаги (как в GNU sort):
-k N — сортировать по столбцу (колонке) №N (разделитель — табуляция по умолчанию).
Например, «sort -k 2» отсортирует строки по второму столбцу каждой строки.
-n — сортировать по числовому значению (строки интерпретируются как числа).
-r — сортировать в обратном порядке (reverse).
-u — не выводить повторяющиеся строки (только уникальные).

Дополнительные флаги:
-M — сортировать по названию месяца (Jan, Feb, ... Dec), т.е. распознавать специфический формат дат.
-b — игнорировать хвостовые пробелы (trailing blanks).
-c — проверить, отсортированы ли данные; если нет, вывести сообщение об этом.
-h — сортировать по числовому значению с учётом суффиксов (например, К = килобайт, М = мегабайт — человекочитаемые размеры).

Программа должна корректно обрабатывать комбинации флагов (например, -nr — числовая сортировка в обратном порядке, и т.д.).
Необходимо предусмотреть эффективную обработку больших файлов.
Код должен проходить все тесты, а также проверки go vet и golint
(понимание, что требуются надлежащие комментарии, имена и структура программы).
*/
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sorter/pkg"
	"strings"
)


func parseConfig() pkg.SortConfig {
	sortConfig := pkg.SortConfig{}
	flag.StringVar(&sortConfig.FilePath, "file", "", "Path to file with data")
	flag.IntVar(&sortConfig.Column, "k", 0, "Column number to sort by")
	flag.StringVar(&sortConfig.Delimiter, "N", "\t", "Column delimiter")
	flag.BoolVar(&sortConfig.IsNumeric, "n", false, "Sort by numeric value")
	flag.BoolVar(&sortConfig.IsReverse, "r", false, "Sort descending (default - ascending)")
	flag.BoolVar(&sortConfig.IsUnique, "u", false, "Show unique rows")
	flag.BoolVar(&sortConfig.IsMonth, "M", false, "Sort by month name")
	flag.BoolVar(&sortConfig.IsIgnoreTrailingBlanks, "b", false, "Ignore trailing blanks")
	flag.BoolVar(&sortConfig.IsSortedCheck, "c", false, "Check if output is sorted")
	flag.BoolVar(&sortConfig.IsSuffixEnabled, "h", false, "Check values based on suffix")
	flag.Parse()

	return  sortConfig
}

func main() {
	config := parseConfig()
	if(config.IsMonth && config.IsNumeric) {
		RaiseErrorAndStop(errors.New("month and numeric flags can't be used at the same time"))
	}
	if(config.IsSuffixEnabled && config.IsNumeric) {
		RaiseErrorAndStop(errors.New("suffix and numeric flags can't be used at the same time"))
	}
	
	var data []string

	if config.FilePath != "" {
		var err error
		data, err = ReadFile(config.FilePath)
		if err != nil {
			RaiseErrorAndStop(err)
		}
	} else {
		data = GenerateSequence(10, 20)
	}

	ShowTable(data)
	sorted:= pkg.Sort(data, config)
	ShowTable(sorted)
}

func RaiseErrorAndStop(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

func ReadFile(filePath string) ([]string, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(file), "\n"), nil
}

func GenerateSequence(minElements, maxElements int) []string {
	var result []string
	/*
		TODO: Сгенерить инфу: id, datetime, month, word, word with trailing blanks, suffix, float64 value
	*/
	return result
}

func ShowTable(data []string) {
	for _, line := range data {
		fmt.Println(line)
	}
}