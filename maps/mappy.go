package maps

import "fmt"

func LearnMaps() {
   fmt.Printf("All about Map Data Structure \n")
   mappy  := make(map[int] string)  // Creating a map Int as key and String as value
   mappy[1] = "Akash"
   fmt.Println("Map:", mappy)
}