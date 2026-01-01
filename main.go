package main

import "fmt"

func main() {
	numbers := []int{1, 4, 5}
	sum := sumup(1, 3, 6, 9)
	anotherSum := sumup(1, numbers...)

	fmt.Println(sum)
	fmt.Println(anotherSum)
}

func sumup(startingValue int, numbers ...int) int {
	sum := startingValue

	for _, val := range numbers {
		sum += val
	}

	return sum
}
