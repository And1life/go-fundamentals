package main

import "fmt"

func main() {
	const appName = "Sentinel"
	const version = "1.0.0"
	const defaultPort = 8080
	const maxConnections = 100

	const (
		RoleGuest = iota
		RoleUser
		RoleModerator
		RoleAdmin
	)

	fmt.Println(appName, version, defaultPort, maxConnections, RoleGuest, RoleUser, RoleModerator, RoleAdmin)
}
