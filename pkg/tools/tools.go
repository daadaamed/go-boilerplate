package tools

import "strconv"

func ParseValue(input string) interface{} {
	if intValue, err := strconv.Atoi(input); err == nil {
		return intValue
	}

	if floatValue, err := strconv.ParseFloat(input, 64); err == nil {
		return floatValue
	}

	return input
}
