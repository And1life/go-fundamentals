package main

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	var cpuUsage float32 = 73.456789
	var memoryUsage float64 = 85.123456789
	responseTime := 0.125

	value1 := 0.1
	value2 := 0.2
	epsilon := 1e-9
	result := value1 + value2

	fmt.Printf("cpuUsage: %v | Type: %T | Size: %d bytes\n", cpuUsage, cpuUsage, unsafe.Sizeof(cpuUsage))
	fmt.Printf("memoryUsage: %v | Type: %T | Size: %d bytes\n", memoryUsage, memoryUsage, unsafe.Sizeof(memoryUsage))
	fmt.Printf("responseTime: %v | Type: %T | Size: %d bytes\n", responseTime, responseTime, unsafe.Sizeof(responseTime))

	fmt.Printf("CPU: %.15f\n", cpuUsage)
	fmt.Printf("Memory: %.15f\n", memoryUsage)

	fmt.Printf("Result: %.20f\n", result)
	fmt.Println(result == 0.3)
	fmt.Println(math.Abs(result-0.3) < epsilon)
}
