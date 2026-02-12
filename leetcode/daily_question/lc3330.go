package main

import "fmt"

func possibleStringCount(word string) int {
	wordLen := len(word)
	wordM := make(map[int]int, wordLen)
	i, j := 0, 1
	for j < wordLen {
		if word[i] == word[j] {
			wordM[i] = j - i + 1
		} else {
			i = j
		}
		j++
	}
	sum := 1
	for _, v := range wordM {
		sum += v - 1
	}
	return sum
}

func main() {
	fmt.Println(possibleStringCount("abbcccc"))
	fmt.Println(possibleStringCount("abcd"))
	fmt.Println(possibleStringCount("aaaa"))
	fmt.Println(possibleStringCount("ere"))
}
