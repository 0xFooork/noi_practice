package main

import "fmt"

func findLucky(arr []int) int {
	arrLen := len(arr)
	arrM := make(map[int]int, arrLen)
	for _, v := range arr {
		arrM[v]++
	}
	result := -1
	for k, v := range arrM {
		if k == v && k > result {
			result = k
		}
	}
	return result
}

func main() {
	fmt.Println(findLucky([]int{2, 2, 3, 4}))
	fmt.Println(findLucky([]int{1, 2, 2, 3, 3, 3}))
	fmt.Println(findLucky([]int{2, 2, 2, 3, 3}))
	fmt.Println(findLucky([]int{7, 7, 7, 7, 7, 7, 7}))
}
