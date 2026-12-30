package main

import (
	"encoding/binary"
	"fmt"
)

func main() {
	var number uint32 = 0x12345678

	buffer := make([]byte, 4)

	binary.BigEndian.PutUint32(buffer, number)

	fmt.Printf("%d\n", number)
	fmt.Printf("%X\n", number)

	fmt.Printf("% X\n", buffer)

	binary.LittleEndian.PutUint32(buffer, number)

	fmt.Printf("% X\n", buffer)
}
