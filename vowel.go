package main 

import "strings"

func Article(word string) string{
	vowel := "aeiouh"
	v := strings.Fields(word)

	for i := 0; i < len(v); i++ {
		if v[i] == "a" && strings.ContainsRune(vowel, rune(v[i+1][0])) {
			v[i] = "an"
		}
		if v[i] == "an" && !strings.ContainsRune(vowel, rune(v[i+1][0])) {
			v[i] = "a"
		}
		if v[i] == "A" && strings.ContainsRune(vowel, rune(v[i+1][0])) {
			v[i] = "An"
		}
		if v[i] == "An" && !strings.ContainsRune(vowel, rune(v[i+1][0])) {
			v[i] = "A"
		}
	}
	return strings.Join(v, " ")
}

