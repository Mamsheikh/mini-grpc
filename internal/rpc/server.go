package rpc

import (
	"fmt"
	"net"

	"github.com/Mamsheikh/mini-grpc/internal/protocol"
	"github.com/Mamsheikh/mini-grpc/internal/transport"
)

type Server struct {
	registry *Registry
}

func NewServer(r *Registry) *Server {
	return &Server{
		registry: r,
	}
}

func (s *Server) Handle(conn net.Conn) {
	defer conn.Close()

	for {
		data, err := transport.ReadFrame(conn)
		if err != nil {
			return
		}

		req, err := protocol.DecodeRequest(data)
		if err != nil {
			return
		}

		handler, ok := s.registry.Get(req.ServiceName, req.MethodName)

		resp := &protocol.Response{
			RequestID: req.RequestID,
		}

		if !ok {
			resp.Status = protocol.ERROR
			resp.Payload = fmt.Appendf(nil, "method %s.%s not found", req.ServiceName, req.MethodName)
		} else {
			result, err := handler(req.Payload)
			if err != nil {
				resp.Status = protocol.ERROR
				resp.Payload = []byte(err.Error())
			} else {
				resp.Status = protocol.OK
				resp.Payload = result
			}
		}

		transport.WriteFrame(conn, resp.Encode())

	}

}
