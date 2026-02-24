package main

import (
	"fmt"
	"math"
)

/*
f[x][y]
f[0][0] = 1
f[1][0] f[1][1] 2
f[2][0] f[2][1] f[2][2] 4
f[3][0] f[3][1] f[3][2] f[3][3] 6
f[4][0] 16
*/
func champagneTower(poured int, query_row int, query_glass int) float64 {
	if query_glass > query_row {
		return 0
	}

	fn := make([][]float64, query_row+1)
	for i := 0; i <= query_row; i++ {
		fn[i] = make([]float64, query_row+1)
		for j := 0; j <= i; j++ {
			if i == 0 && j == 0 {
				fn[i][j] = float64(poured)
				continue
			}

			if fn[i-1][j] > 1 {
				fn[i][j] += (fn[i-1][j] - float64(1)) / float64(2)
			}
			if j+1 <= query_row && fn[i-1][j] > 1 {
				fn[i][j+1] += (fn[i-1][j] - float64(1)) / float64(2)
			}
			//fmt.Println(i, j, fn[i][j])

			if query_row == i && query_glass == j {
				return math.Min(1, fn[query_row][query_glass])
			}
		}
	}
	return math.Min(1, fn[query_row][query_glass])
}

func main() {
	fmt.Println(champagneTower(1, 1, 1))
	fmt.Println(champagneTower(2, 1, 1))
	fmt.Println(champagneTower(100000009, 33, 17))
}
