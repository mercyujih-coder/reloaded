package main

import (
	
	"strings"
	"strconv"
)

func UpLowCap(word string) string {
	g := strings.Fields(word)
	for i := 0; i < len(g); i++ {
		if g[i] == "(up)" {
			g[i-1] = strings.ToUpper(g[i-1])
			g = append(g[:i], g[i+1:]...)
		}

		if g[i] == "(low)" {
			g[i-1] = strings.ToLower(g[i-1])
			g = append(g[:i], g[i+1:]...)
		}

		if g[i] == "(cap)" {
			g[i-1] = strings.ToUpper(g[i-1][:1]) + strings.ToLower(g[i-1][1:])
			g = append(g[:i], g[i+1:]...)
		}


	}
	return strings.Join(g, " ")
}

func UpN(word string) string {
	f := strings.Fields(word)
	for i := 1; i < len(f); i++ {
		if strings.HasPrefix(f[i], "(") && !strings.HasSuffix(f[i], ")") {
			modifier := f[i] + f[i+1]
			modifier = strings.Trim(modifier, "()")
			d := strings.Split(modifier, ",")
			command := d[0]
			num, _ := strconv.Atoi(d[1])
			for m := i - num; m < i; m++ {
				switch command{
				case "up": 
					f[m] = strings.ToUpper(f[m])
				case "low":
					f[m] = strings.ToLower(f[m])
				case "cap":
					f[m] = strings.ToUpper(f[m][:1]) + strings.ToLower(f[m][1:])
				}
				
			}
			f = append(f[:i], f[i+2:]...)
		}
	}
	return strings.Join(f, " ")
}

