package main

import "fmt"

func longestSubsequenceRepeatedK(s string, k int) string {
	sLen := len(s)
	m := make(map[byte]int, sLen)
	for i := 0; i < sLen; i++ {
		m[s[i]]++
	}
	subS := ""
	for i := 0; i < sLen; i++ {
		if m[s[i]] >= k {
			subS += string(m[s[i]])
		}
	}
	i, j, subSLen := 0, 1, len(subS)
	for j < subSLen {
		if subS[j] == subS[i] {
			i++
		}
		j++
	}
}

func main() {
	fmt.Println(longestSubsequenceRepeatedK("letsleetcode", 2))
}
