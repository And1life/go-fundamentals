package main

import (
	"fmt"
	"strconv"
)

func main() {
	number := 42
	convertedFloat := float64(number)

	price := 19.99
	convertedInt := int(price)

	largeNumber := 300
	convertedByte := uint8(largeNumber)

	port := 8080
	convertedString := strconv.Itoa(port)

	charCode := 65
	convertedChar := string(rune(charCode))

	fmt.Printf("%v (%T) -> %v (%T)\n",
		number, number, convertedFloat, convertedFloat)

	fmt.Printf("%v (%T) -> %v (%T)\n",
		price, price, convertedInt, convertedInt)

	fmt.Printf("%v (%T) -> %v (%T)\n",
		largeNumber, largeNumber, convertedByte, convertedByte)

	fmt.Printf("%v (%T) -> %q (%T)\n",
		port, port, convertedString, convertedString)

	fmt.Printf("%v (%T) -> %q (%T)\n",
		charCode, charCode, convertedChar, convertedChar)
}
