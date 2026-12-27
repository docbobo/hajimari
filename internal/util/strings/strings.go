package strings

import (
	"strconv"
	"strings"
)

func ParseBool(str string) bool {
	boolVal, err := strconv.ParseBool(str)
	if err != nil {
		return false
	}
	return boolVal
}

// SplitList splits a comma-separated string into trimmed, non-empty items.
func SplitList(str string) []string {
	list := []string{}
	for _, item := range strings.Split(str, ",") {
		if item = strings.TrimSpace(item); item != "" {
			list = append(list, item)
		}
	}
	return list
}

// ContainsBetweenDelimiter checks if the search string is present between delimiters of a full string
func ContainsBetweenDelimiter(fullString string, search string, delimiter string) bool {
	splitted := strings.Split(fullString, delimiter)
	for _, split := range splitted {
		if split == search {
			return true
		}
	}
	return false
}
