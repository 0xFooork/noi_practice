package main

import (
	"math"
)

func digitCount(num int) int {
	count := 0
	for num > 0 {
		count++
		num /= 10
	}
	return count
}

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	count := digitCount(x)
	for i := 0; i < count/2; i++ {
		left := x / int(math.Pow(10, float64(count-1-i))) % 10
		right := x % 10
		if left != right {
			return false
		}
		x /= 10
		count--
	}
	return true
}

func main() {
	println(isPalindrome(121121))
	println(isPalindrome(-121))
	println(isPalindrome(10))
	println(isPalindrome(-101))
}
