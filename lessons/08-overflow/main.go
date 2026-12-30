package main

import "fmt"

func main() {
	var unsignedMax uint8 = 255
	var unsignedMin uint8 = 0

	var signedMax int8 = 127
	var signedMin int8 = -128

	fmt.Println(unsignedMax, unsignedMin, signedMax, signedMin)

	unsignedMax++
	signedMax++
	unsignedMin--
	signedMin--

	fmt.Println(unsignedMax, unsignedMin, signedMax, signedMin)
}
