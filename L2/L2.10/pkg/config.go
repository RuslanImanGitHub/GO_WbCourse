package pkg

type SortConfig struct {
	FilePath               string
	Column                 int
	Delimiter              string
	IsNumeric              bool
	IsReverse              bool
	IsUnique               bool
	IsMonth                bool
	IsIgnoreTrailingBlanks bool
	IsSortedCheck          bool
	IsSuffixEnabled        bool //Only suffix expected, no measurement units
}