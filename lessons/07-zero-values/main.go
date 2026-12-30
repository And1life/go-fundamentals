package main

import "fmt"

func main() {
	var connections int
	var port uint16
	var cpuUsage float64
	var isRunning bool
	var hostname string
	var traffic uint64

	fmt.Printf("Connections: %v | Type: %T\n", connections, connections)
	fmt.Printf("Port: %v | Type: %T\n", port, port)
	fmt.Printf("CpuUsage: %v | Type: %T\n", cpuUsage, cpuUsage)
	fmt.Printf("isRunning: %v | Type: %T\n", isRunning, isRunning)
	fmt.Printf("Hostname: %q | Type: %T\n", hostname, hostname)
	fmt.Printf("Traffic: %v | Type: %T\n", traffic, traffic)

	connections = 8
	port = 443
	cpuUsage = 50.5
	isRunning = true
	hostname = "PC"
	traffic = 8000000

	fmt.Printf("Connections: %v | Type: %T\n", connections, connections)
	fmt.Printf("Port: %v | Type: %T\n", port, port)
	fmt.Printf("CpuUsage: %v | Type: %T\n", cpuUsage, cpuUsage)
	fmt.Printf("isRunning: %v | Type: %T\n", isRunning, isRunning)
	fmt.Printf("Hostname: %q | Type: %T\n", hostname, hostname)
	fmt.Printf("Traffic: %v | Type: %T\n", traffic, traffic)
}
