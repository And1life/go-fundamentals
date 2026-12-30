package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	english := "Hello"
	russian := "Привет"
	emoji := "Go 🚀"

	fmt.Printf("Value: %v\nBytes: %v\nRunes: %v\nHex: % X\n", english, len(english), utf8.RuneCountInString(english), english)
	fmt.Printf("Value: %v\nBytes: %v\nRunes: %v\nHex: % X\n", russian, len(russian), utf8.RuneCountInString(russian), russian)
	fmt.Printf("Value: %v\nBytes: %v\nRunes: %v\nHex: % X\n", emoji, len(emoji), utf8.RuneCountInString(emoji), emoji)
}
