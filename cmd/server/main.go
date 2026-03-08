package main

import (
	"encoding/binary"

	"github.com/Mamsheikh/mini-grpc/internal/rpc"
	"github.com/Mamsheikh/mini-grpc/internal/transport"
)

func main() {

	registry := rpc.NewRegistry()
	registry.Register("Calculator", "Add", func(payload []byte) ([]byte, error) {
		// decode a and b FROM payload
		a := binary.BigEndian.Uint32(payload[0:4])
		b := binary.BigEndian.Uint32(payload[4:8])

		// compute result
		result := a + b

		// encode result INTO bytes
		res := make([]byte, 4)
		binary.BigEndian.PutUint32(res, result)
		return res, nil
	})
	registry.Register("Calculator", "Multiply", func(payload []byte) ([]byte, error) {
		a := binary.BigEndian.Uint32(payload[0:4])
		b := binary.BigEndian.Uint32(payload[4:8])

		result := a * b

		res := make([]byte, 4)
		binary.BigEndian.PutUint32(res, result)
		return res, nil
	})

	server := rpc.NewServer(registry)
	tcpServer := transport.NewTCPServer(":8080", server.Handle)
	if err := tcpServer.Start(); err != nil {
		panic(err)
	}
}
