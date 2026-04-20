package main

import (
	"regexp"
)

func Punctuation(s string) string {
	re := regexp.MustCompile(`\s*([.,;:?!]+)`)
	s = re.ReplaceAllString(s, "$1")

	re1 := regexp.MustCompile(`([.,;:?!]+)\s*`)
	s = re1.ReplaceAllString(s, "$1 $2")
	return s
}

func Quote(s string) string {
	re := regexp.MustCompile(`'\s*(.*?)*\s*'`)
	s = re.ReplaceAllString(s, "'$1'")

	re1 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	s = re1.ReplaceAllString(s, ` "$1" `)
	return s
}
