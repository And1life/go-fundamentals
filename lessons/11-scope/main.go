package main

import "fmt"

func main() {
	port := 8080
	{
		port := 443
		fmt.Println(port)
	}
	fmt.Println(port)

	{
		port = 3000
	}
	fmt.Println(port)
}
