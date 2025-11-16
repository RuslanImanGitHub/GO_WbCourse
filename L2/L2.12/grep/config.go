package grep

type GrepConfig struct {
	AfterContext  int  // -A N — после каждой найденной строки дополнительно вывести N строк после неё (контекст).
	BeforeContext int  // -B N — вывести N строк до каждой найденной строки.
	Context       int  // -C N — вывести N строк контекста вокруг найденной строки (включает и до, и после; эквивалентно -A N -B N).
	Count         bool // -c — выводить только то количество строк, что совпадающих с шаблоном (т.е. вместо самих строк — число).
	IgnoreCase    bool // -i — игнорировать регистр.
	InvertMatch   bool // -v — инвертировать фильтр: выводить строки, не содержащие шаблон.
	FixedString   bool // -F — воспринимать шаблон как фиксированную строку, а не регулярное выражение (т.е. выполнять точное совпадение подстроки).
	LineNumber    bool // -n — выводить номер строки перед каждой найденной строкой.
}

// Ensures that Context gets higher of the two values - upperBound = (-C || -A) &&  lowerBound = (-C || -B)
func (c *GrepConfig) Contextualize() {
	if c.Context > 0 {
		if c.AfterContext < c.Context {
			c.AfterContext = c.Context
		}
		if c.BeforeContext < c.Context {
			c.BeforeContext = c.Context
		}
	}
}