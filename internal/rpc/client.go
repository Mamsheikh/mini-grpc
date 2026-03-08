package rpc

import (
	"fmt"
	"sync"

	"github.com/Mamsheikh/mini-grpc/internal/protocol"
	"github.com/Mamsheikh/mini-grpc/internal/transport"
)

type Client struct {
	conn    *transport.TCPClient
	pending map[uint32]chan *protocol.Response
	mu      sync.Mutex
	nextID  uint32
}

func NewClient(addr string) (*Client, error) {
	conn := transport.NewTCPClient(addr)
	if err := conn.Connect(); err != nil {
		return nil, err
	}

	c := &Client{
		conn:    conn,
		pending: make(map[uint32]chan *protocol.Response),
	}
	go c.readResponses()

	return c, nil
}

func (c *Client) Call(service, method string, payload []byte) ([]byte, error) {
	c.mu.Lock()
	id := c.nextID
	c.nextID++

	ch := make(chan *protocol.Response, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	req := &protocol.Request{
		RequestID:   id,
		ServiceName: service,
		MethodName:  method,
		Payload:     payload,
	}

	c.conn.Send(req.Encode())

	resp := <-ch
	if resp.Status == protocol.ERROR {
		return nil, fmt.Errorf("%s", string(resp.Payload))
	}
	return resp.Payload, nil

}

func (c *Client) readResponses() {
	for {
		data, err := c.conn.Receive()
		if err != nil {
			return
		}
		resp, err := protocol.DecodeResponse(data)
		if err != nil {
			return
		}

		c.mu.Lock()
		ch := c.pending[resp.RequestID]
		delete(c.pending, resp.RequestID)
		c.mu.Unlock()
		ch <- resp
	}
}

func (c *Client) Close() error {
	return c.conn.Close()
}
