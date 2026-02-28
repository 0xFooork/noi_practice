package main

import (
	"fmt"
	"math"
)

func concatenatedBinary(n int) int {
	modData := int(math.Pow10(9)) + 7
	sum := 1
	for i := 2; i <= n; i++ {
		sum = ((sum<<(int(math.Log2(float64(i)))+1))%modData + i) % modData
	}
	return sum
}

func main() {
	fmt.Println(concatenatedBinary(1))
	fmt.Println(concatenatedBinary(3))
	fmt.Println(concatenatedBinary(12))
}
