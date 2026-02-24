package main

import (
	"fmt"
)

func countBinarySubstrings(s string) int {
	count := 0
	for i := 0; i < len(s); {
		num0, num1 := 0, 0
		flag := false
		if s[i] == '0' {
			num0++
		} else {
			num1++
		}
		flipTime := 1
		lastNum := s[i]
		for j := i + 1; j < len(s); j++ {
			if lastNum != s[j] {
				flipTime++
				lastNum = s[j]
			}
			if flipTime > 2 {
				if num0 > num1 {
					i += num0 - num1
				} else {
					i += num1 - num0
				}
				flag = true
				//fmt.Println(i, j, num0, num1)
				break
			}
			if s[j] == '0' {
				num0++
			} else if s[j] == '1' {
				num1++
			}
			//fmt.Println(i, j, num0, num1, count)
			if num0 == num1 {
				count += num0
				i += num0
				flag = true
				break
			}
		}
		if !flag {
			i++
		}
	}
	return count
}

func main() {
	fmt.Println(countBinarySubstrings("00110011"))
	fmt.Println(countBinarySubstrings("10101"))
	fmt.Println(countBinarySubstrings("00100"))
}
