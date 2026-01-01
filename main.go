package main

import "fmt"

type transformFn func(int) int

func main() {
	numbers := []int{1, 2, 3}
	double := getTransformer(2)
	triple := getTransformer(3)

	// Anonymous function
	transformed := transformNumbers(&numbers, func(number int) int {
		return number * 2
	})

	doubled := transformNumbers(&numbers, double)
	tripled := transformNumbers(&numbers, triple)

	fmt.Println(transformed)
	fmt.Println(doubled)
	fmt.Println(tripled)
}

func transformNumbers(numbers *[]int, transform func(int) int) []int {
	transformedNumbers := []int{}

	for _, val := range *numbers {
		transformedNumbers = append(transformedNumbers, transform(val))
	}

	return transformedNumbers
}

func getTransformer(factor int) func(int) int {
	return func(number int) int {
		return number * factor
	}
}
