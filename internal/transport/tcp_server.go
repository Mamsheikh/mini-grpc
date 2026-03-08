package transport

import (
	"fmt"
	"net"
)

type HandlerFunc func(conn net.Conn)

type TCPServer struct {
	addr    string
	handler HandlerFunc
}

func NewTCPServer(addr string, handler func(conn net.Conn)) *TCPServer {
	return &TCPServer{
		addr:    addr,
		handler: handler,
	}
}

func (s *TCPServer) Start() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}

	defer lis.Close()

	fmt.Println("Listening on ", s.addr)

	for {
		conn, err := lis.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

func (s *TCPServer) handleConnection(conn net.Conn) {
	defer conn.Close()
	s.handler(conn)
}
