package main

import (
	"advent-of-code/utils"
	"fmt"
	"math"
	"slices"
)

type elememt struct {
	freq   int
	number int
}

func initializeList(startPoint int) [3]elememt {
	return [3]elememt{
		{
			freq:   startPoint,
			number: -1,
		},
		{
			freq:   startPoint,
			number: -1,
		},
		{
			freq:   startPoint,
			number: -1,
		},
	}
}

func main() {
	num := utils.ParseInputArray("input.txt")
	mostFrequent := initializeList(0)
	leastFrequent := initializeList(math.MaxInt)

	fmt.Println(solve(num, mostFrequent, func(a, b int) bool {
		return a >= b
	}))

	fmt.Println(solve(num, leastFrequent, func(a, b int) bool {
		return a <= b
	}))
}

func solve(input []int, elemList [3]elememt, fn func(int, int) bool) int {
	slices.Sort(input)

	for i := 0; i < len(input); i++ {
		num := elememt{
			freq:   0,
			number: input[i],
		}
		ind := i

		for i < len(input)-1 && input[i+1] == num.number {
			i++
		}
		num.freq = i - ind + 1

		if fn(num.freq, elemList[0].freq) {
			elemList[2] = elemList[1]
			elemList[1] = elemList[0]
			elemList[0] = num
		} else if fn(num.freq, elemList[1].freq) {
			elemList[2] = elemList[1]
			elemList[1] = num
		} else if fn(num.freq, elemList[2].freq) {
			elemList[2] = num
		}

	}

	return elemList[0].number * elemList[1].number * elemList[2].number
}
