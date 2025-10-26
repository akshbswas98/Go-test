package main

import (
	"fmt"
    a "example.com/gotest/arrays"
    s "example.com/gotest/slices"
    m "example.com/gotest/maps"
)



func main () {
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

}