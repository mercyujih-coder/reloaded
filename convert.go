package main

import (
	"strconv"
	"strings"
)

func HexAndBin(word string) string {
	f := strings.Fields(word)
	for i := 0; i < len(f); i++ {
		if f[i] == "(hex)" {
			val, err := strconv.ParseInt(f[i-1], 16, 64)
			if err == nil {
				f[i-1] = strconv.FormatInt(val, 10)
			}
			f = append(f[:i], f[i+1:]...)
		}


		if f[i] == "(bin)" {
			val, err := strconv.ParseInt(f[i-1], 2, 64)
			if err == nil {
				f[i-1] = strconv.FormatInt(val, 10)
			}
			f = append(f[:i], f[i+1:]...)
		}

	}
	return strings.Join(f, " ")
}

