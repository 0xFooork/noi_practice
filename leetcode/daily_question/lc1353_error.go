package main

import (
	"fmt"
	"sort"
)

func maxEvents(events [][]int) int {
	sort.Slice(events, func(i, j int) bool {
		if events[i][1] == events[j][1] {
			return events[i][0] < events[j][0]
		}
		return events[i][1] < events[j][1]
	})
	i, eventsLen := 0, len(events)
	result, maxValue := 0, 0
	flag := make(map[int]struct{}, eventsLen)
	for i < eventsLen {
		if events[i][1] <= maxValue {
			i++
			continue
		}
		if maxValue < events[i][0] {
			maxValue = events[i][0]
		}
		for j := maxValue; j <= events[i][1]; j++ {
			if _, ok := flag[j]; !ok {
				result++
				flag[j] = struct{}{}
				maxValue = j
				break
			}
		}
		i++
	}
	return result
}

func main() {
	fmt.Println(maxEvents([][]int{[]int{1, 2}, []int{2, 3}, []int{3, 4}}))
	fmt.Println(maxEvents([][]int{[]int{1, 2}, []int{2, 3}, []int{3, 4}, []int{1, 2}}))
	fmt.Println(maxEvents([][]int{[]int{1, 2}, []int{1, 2}, []int{3, 3}, []int{1, 5}, []int{1, 5}}))
}
