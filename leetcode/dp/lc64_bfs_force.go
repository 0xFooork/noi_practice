package main

import "fmt"

type position struct {
	X     int
	Y     int
	Value int
}

func minPathSum(grid [][]int) int {
	row, line := len(grid), len(grid[0])
	pathValue := make([]position, 0, 1024)
	pathValue = append(pathValue, position{
		X:     0,
		Y:     0,
		Value: grid[0][0],
	})
	for {
		if pathValue[0].X == row-1 && pathValue[0].Y == line-1 {
			break
		}
		newPathValue := make([]position, 0, 1024)
		for _, v := range pathValue {
			if v.X+1 < row {
				newPathValue = append(newPathValue, position{
					X:     v.X + 1,
					Y:     v.Y,
					Value: v.Value + grid[v.X+1][v.Y],
				})
			}

			if v.Y+1 < line {
				newPathValue = append(newPathValue, position{
					X:     v.X,
					Y:     v.Y + 1,
					Value: v.Value + grid[v.X][v.Y+1],
				})
			}
		}
		pathValue = append([]position{}, newPathValue...)
		//fmt.Println(pathValue)
	}
	minPath := pathValue[0].Value
	for _, v := range pathValue {
		if minPath > v.Value {
			minPath = v.Value
		}
	}
	return minPath
}

func main() {
	grid := [][]int{
		[]int{1, 3, 1},
		[]int{1, 5, 1},
		[]int{4, 2, 1},
	}
	fmt.Println(minPathSum(grid))
}
