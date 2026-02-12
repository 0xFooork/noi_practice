package main

import "fmt"

func kthCharacter(k int) byte {
	if k == 1 {
		return 'a'
	}
	str := "a"
	i := 1
	for {
		newStr := ""
		for j := 0; j < len(str); j++ {
			if str[j] >= 'a' && str[j] < 'z' {
				newStr += string(str[j] + 1)
			} else if str[j] == 'z' {
				newStr += "a"
			}
		}
		str += newStr
		if i > k {
			break
		}
		i *= 2
	}
	return str[k-1]
}

func main() {
	fmt.Printf("%c\n", kthCharacter(5))
	fmt.Printf("%c\n", kthCharacter(10))
}
