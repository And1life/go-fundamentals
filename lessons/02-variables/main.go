package main

import "fmt"

var appName string = "Go Fundamentals"

func main() {
	userName := "Anatoly"
	age := 26
	isDeveloper := true
	experience := 5
	experience++
	temperature := 36.6
	symbol := 'A'
	port := 8080

	fmt.Printf("appName: %v (%T)\n", appName, appName)
	fmt.Printf("userName: %v (%T)\n", userName, userName)
	fmt.Printf("age: %d (%T)\n", age, age)
	fmt.Printf("isDeveloper: %v (%T)\n", isDeveloper, isDeveloper)
	fmt.Printf("experience: %v (%T)\n", experience, experience)
	fmt.Printf("temperature: %v (%T)\n", temperature, temperature)
	fmt.Printf("symbol: %v (%T)\n", symbol, symbol)
	fmt.Printf("port: %v (%T)\n", port, port)
}
