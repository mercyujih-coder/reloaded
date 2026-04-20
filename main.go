package main

import (
	"os"
	"fmt"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: <sample.txt> <result.txt>")
	}

	input := os.Args[1]
	output := os.Args[2]

	val, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("Error: ", err)
	}

	result := string(val)
	process := HexAndBin(result)
	process = UpLowCap(process)
	process = UpN(process)
	process = Article(process)
	process = Punctuation(process)
	process = Quote(process)

	err = os.WriteFile(output, []byte(process), 0644)
		if err != nil {
			fmt.Println("Invalid")
		}
		fmt.Println("Welldone, Mercy.")
}