package pkg

func compareNumerics(a, b string, reverse bool) (bool, error) {
	numA, err := parseNumeric(a)
	if err != nil {
		return false, err
	}
	numB, err := parseNumeric(b)
	if err != nil {
		return false, err
	}

	if !reverse {
		return numA < numB, nil
	}
	return numA > numB, nil
}

func compareMonth(a, b string, reverse bool) (bool, error) {
	numA, err := parseMonth(a)
	if err != nil {
		return false, err
	}
	numB, err := parseMonth(b)
	if err != nil {
		return false, err
	}

	if !reverse {
		return numA < numB, nil
	}
	return numA > numB, nil
}

func compareSuffix(a, b string, reverse bool) (bool, error) {
	numA, err := parseSuffix(a)
	if err != nil {
		return false, err
	}
	numB, err := parseSuffix(b)
	if err != nil {
		return false, err
	}

	if !reverse {
		return numA < numB, nil
	}
	return numA > numB, nil
}