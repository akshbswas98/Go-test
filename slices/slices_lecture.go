package slices

import "fmt"

func LearnSlices() {

	fmt.Printf("All about Slice Data Structure \n")
	var slice []int
	slice = append(slice, 10)
	slice = append(slice, 20)
	slice = append(slice, 30)
	fmt.Println("Slice:", slice)

	sliceWithFixedSize := make([]int, 3)
	fmt.Println("Slice with fixed size:", sliceWithFixedSize)

}
