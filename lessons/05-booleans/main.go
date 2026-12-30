package main

import "fmt"

func main() {
	isAuthenticated := true
	isAdmin := false
	isBlocked := false
	isOwner := true

	canView := isAuthenticated && !isBlocked
	canEdit := isAuthenticated && !isBlocked && (isAdmin || isOwner)
	canDelete := isAuthenticated && !isBlocked && isAdmin

	fmt.Printf("CanView - %v\n", canView)
	fmt.Printf("CanEdit - %v\n", canEdit)
	fmt.Printf("CanDelete - %v\n", canDelete)
}
