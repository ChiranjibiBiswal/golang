package main

import "fmt"

// printData prints a value of any type. The type parameter T is inferred from data.
func printData[T any](data T) {
	fmt.Println("Printing data:", data)
}

// printDetails prints a value whose type can be compared.
// It demonstrates the comparable constraint, even though fmt.Println does not require comparison.
func printDetails[T comparable](data T) {
	fmt.Println("Printing data:", data)
}

func printSlice[T string | int](data []T) {

	for _, v := range data {
		fmt.Println("Printing slice data:", v)
	}
}

func main() {
	printData("Rakesh")
	printData(24)

	printSlice([]string{"apple", "banana", "cherry"})
	printSlice([]int{1, 2, 3})
	// printSlice([]bool{true, false, true}) // This will cause a compile-time error because bool is not allowed in printSlice.
}
