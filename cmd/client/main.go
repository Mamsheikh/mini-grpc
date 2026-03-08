package main

import (
	"encoding/binary"
	"fmt"

	"github.com/Mamsheikh/mini-grpc/internal/rpc"
)

func main() {
	client, err := rpc.NewClient(":8080")
	if err != nil {
		panic(err)
	}

	payload := make([]byte, 8)
	a := 5
	b := 3
	binary.BigEndian.PutUint32(payload[0:4], uint32(a))
	binary.BigEndian.PutUint32(payload[4:8], uint32(b))

	result, err := client.Call("Calculator", "Add", payload)
	if err != nil {
		panic(err)
	}
	sum := binary.BigEndian.Uint32(result)
	fmt.Printf("Add(%d, %d) = %d\n", a, b, sum)

	a = 14
	b = 14
	binary.BigEndian.PutUint32(payload[0:4], uint32(a))
	binary.BigEndian.PutUint32(payload[4:8], uint32(b))

	result, err = client.Call("Calculator", "Multiply", payload)
	if err != nil {
		panic(err)
	}
	prod := binary.BigEndian.Uint32(result)
	fmt.Printf("Multiply(%d, %d) = %d\n", a, b, prod)

}
