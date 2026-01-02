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


	//Interfaces
	canSteer(Car("Car"))
	canSteer(MotorCycle("MotorCycle"))
	

}


//Interfaces

type Car string
type MotorCycle string

type Drive interface {
	steer()
}

func (c Car) steer() {
	fmt.Println("Car is steering")
}
func (m MotorCycle) steer() {
	fmt.Println("Motorcycle can Stter")

}
func canSteer(d Drive){
	d.steer()
}

# Vehicle Management System — Assignment Specification

## Overview
In this assignment, you will work with **custom-defined types, interfaces, and error handling** by simulating a simple **vehicle management system**. The system will support multiple vehicle types, enforce common behavior through interfaces, and handle errors gracefully.

---

## Step 1: Define Custom Types
1. Create a base **Vehicle** type containing common properties such as:
   - Brand  
   - Model  
   - Year  
   - Color  

2. Define three custom vehicle types that embed the Vehicle type:
   - **Car**
     - Number of doors
     - Engine type
   - **Boat**
     - Length
     - Propulsion type
   - **Motorcycle**
     - Number of wheels
     - Sidecar availability (yes/no)

Each vehicle type should extend the base Vehicle with its own specific properties.

---

## Step 2: Create an Interface
1. Declare a **VehicleInterface** that defines behavior common to all vehicle types.
2. The interface should require methods such as:
   - Start
   - Stop
   - Steer

All vehicle types must implement this interface.

---

## Step 3: Implement Error Handling
1. Define a custom error type (e.g., `VehicleError`) that:
   - Implements the standard error interface
   - Includes additional contextual information about the error

2. Handle potential errors when:
   - Adding a vehicle to the system
   - Performing vehicle operations  

Errors should be returned using the custom error type where applicable.

---

## Step 4: Create a Management System
1. Implement a mechanism to:
   - Add new vehicles to the system
   - Return the newly added vehicle

2. Provide functionality to:
   - Start a vehicle and handle any errors that may occur
   - Stop a vehicle

The management system should interact with vehicles only through the defined interface.

---

## Step 5: Test Your Implementation
1. Create multiple vehicles of each type (Car, Boat, Motorcycle).
2. Add them to the vehicle management system.
3. Test core functionality, including:
   - Starting vehicles
   - Stopping vehicles
   - Error handling scenarios


