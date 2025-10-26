package arrays

import "fmt"

func Learn() {
	var array [3]int

	array[0] = 10
	array[1] = 20
	array[2] = 30

	literal := [2]int{3, 55}
	_ = literal
	// fmt.Println("Array:", array)
	// fmt.Println("Literal Array:", literal)

	for i := 0; i < len(array); i++ {
		fmt.Println(array[i])
	}
	for i, val := range array {
		fmt.Println(i)
		fmt.Println(val)
	}
	for _, val := range array {
		fmt.Println(val) // ignore index, print only value
	}
}
