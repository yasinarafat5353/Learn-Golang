package main

import (
	"fmt"
	
)

func main() {
	fmt.Println("hello world")

	// simple values
	// int
	fmt.Println(1 + 1)
	// string
	fmt.Println("Hello golang")
	// bool
	fmt.Println(true)
	fmt.Println(false)
	// floats
	fmt.Println(10.45)
	fmt.Println(7.6 / 3.8)

	// variables 
	// var name string = "yasin "

	// infer
	var name = "arfat"
	fmt.Println(name)
	var isAdult bool = true
	fmt.Println(isAdult)
	// namber
	var age int =70
	fmt.Println(age)


	// shorthand syntax
	names:= "sakib"

	fmt.Println(names)

}