package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var connections int = 150
	var port uint16 = 443
	var packetByte byte = 255
	var temperature int8 = -20
	var timestamp int64 = 1700000000
	var traffic uint64 = 5000000000

	fmt.Printf("connections: %v | Type: %T | Size: %d bytes\n", connections, connections, unsafe.Sizeof(connections))
	fmt.Printf("port: %v | Type: %T | Size: %d bytes\n", port, port, unsafe.Sizeof(port))
	fmt.Printf("packetByte: %v | Type: %T | Size: %d bytes\n", packetByte, packetByte, unsafe.Sizeof(packetByte))
	fmt.Printf("temperature: %v | Type: %T | Size: %d bytes\n", temperature, temperature, unsafe.Sizeof(temperature))
	fmt.Printf("timestamp: %v | Type: %T | Size: %d bytes\n", timestamp, timestamp, unsafe.Sizeof(timestamp))
	fmt.Printf("traffic: %v | Type: %T | Size: %d bytes", traffic, traffic, unsafe.Sizeof(traffic))
}
