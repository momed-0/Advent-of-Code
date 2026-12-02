package main

import (
	"advent-of-code/utils"
	"fmt"
	"slices"
)

type elememt struct {
	freq   int
	number int
}

func main() {
	num := utils.ParseInputArray("input.txt")

	fmt.Print(solve(num))
}

func solve(input []int) int {
	slices.Sort(input)

	num1 := elememt{
		freq:   0,
		number: -1,
	}
	num2 := elememt{
		freq:   0,
		number: -1,
	}
	num3 := elememt{
		freq:   0,
		number: -1,
	}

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

		compare(&num1, &num2, &num3, &num)
	}

	return num1.number * num2.number * num3.number
}

func compare(num1 *elememt, num2 *elememt, num3 *elememt, num *elememt) {
	if num.freq >= num1.freq {
		swap(num3, num2)
		swap(num2, num1)
		swap(num1, num)
	} else if num.freq >= num2.freq {
		swap(num3, num2)
		swap(num2, num)
	} else if num.freq >= num3.freq {
		swap(num3, num)
	}
}

// replace a with b
func swap(a *elememt, b *elememt) {
	tmp := elememt{
		freq:   b.freq,
		number: b.number,
	}
	b.freq = a.freq
	b.number = a.number

	a.freq = tmp.freq
	a.number = tmp.number
}
