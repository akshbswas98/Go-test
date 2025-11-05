package main

import (
	"fmt"

	a "example.com/gotest/arrays"
	m "example.com/gotest/maps"
	s "example.com/gotest/slices"
)

// Structs
var name struct {
	value int
	num   float32
	str   string
}

func main() {
	fmt.Println("Hello World")
	fmt.Printf("Hello %s\n", "Akash")

	//Declaration of variables
	var integerOne int
	fmt.Println("Integer One:", integerOne)

	//Declaration and assignment of variables
	i3 := 10
	fmt.Println("Integer Three:", i3)

	a.Learn()

	s.LearnSlices()

	m.LearnMaps()
    name.value = 10
    name.num = 20.5
    name.str = "Akash"
	fmt.Println(name)

}
