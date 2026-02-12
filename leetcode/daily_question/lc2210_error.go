package main

import "fmt"

func countHillValley(nums []int) int {
	numsLen, sum := len(nums), 0
	lastX, lastY := [2]int{-1, -1}, [2]int{-1, -1}
	currX, currY := -1, -1
	for i := 0; i < numsLen; i++ {
		xFlag := [2]bool{false, false}
		yFlag := [2]bool{false, false}
		for x := 0; x < i; x++ {
			if nums[x] > nums[i] {
				xFlag[0] = true
				lastX[0] = x
			} else if nums[x] < nums[i] {
				xFlag[1] = true
				lastX[1] = x
			}
			if xFlag[0] && xFlag[1] {
				break
			}
		}
		if !xFlag[0] && !xFlag[1] {
			continue
		}
		for y := i + 1; y < numsLen; y++ {
			if nums[y] > nums[i] && !yFlag[0] {
				yFlag[0] = true
				lastY[0] = y
			} else if nums[y] < nums[i] && !yFlag[1] {
				yFlag[1] = true
				lastY[1] = y
			}
			if yFlag[0] && yFlag[1] {
				break
			}
		}
		fmt.Printf("i: %d, nums: %d, xFlag: %v, yFlag: %v, currX: %d, currY: %d, lastX: %d, lastY: %d, sum: %d\n", i, nums[i], xFlag, yFlag, currX, currY, lastX, lastY, sum)
		if (xFlag[0] && yFlag[0]) && (xFlag[1] && yFlag[1]) {
			if (i-lastX[0])+(lastY[0]-i) < (i-lastX[1])+(lastY[1]-i) {
				if currX == lastX[0] && currY == lastY[0] {
					continue
				}
				sum++
				currX = lastX[0]
				currY = lastY[0]
			} else {
				if currX == lastX[1] && currY == lastY[1] {
					continue
				}
				sum++
				currX = lastX[1]
				currY = lastY[1]
			}
		} else if xFlag[0] && yFlag[0] {
			if currX == lastX[0] && currY == lastY[0] {
				continue
			}
			sum++
			currX = lastX[0]
			currY = lastY[0]
		} else if xFlag[1] && yFlag[1] {
			if currX == lastX[1] && currY == lastY[1] {
				continue
			}
			sum++
			currX = lastX[1]
			currY = lastY[1]
		}
	}
	return sum
}

func main() {
	//fmt.Println(countHillValley([]int{2, 4, 1, 1, 6, 5}))
	//fmt.Println(countHillValley([]int{6, 6, 5, 5, 4, 1}))
	//fmt.Println(countHillValley([]int{8, 2, 5, 7, 7, 2, 10, 3, 6, 2}))
	fmt.Println(countHillValley([]int{35, 29, 9, 63, 32, 9, 57, 78, 47, 99, 59, 49, 88, 1, 27, 51, 73, 92}))
}
