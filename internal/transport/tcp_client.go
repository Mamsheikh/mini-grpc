package transport

import (
	"errors"
	"net"
)

type TCPClient struct {
	addr string
	conn net.Conn
}

func NewTCPClient(addr string) *TCPClient {
	return &TCPClient{
		addr: addr,
	}
}

func (c *TCPClient) Connect() error {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return err
	}
	c.conn = conn
	return nil
}
func (c *TCPClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *TCPClient) Send(data []byte) error {
	if c.conn == nil {
		return errors.New("not connected")
	}
	return WriteFrame(c.conn, data)
}
func (c *TCPClient) Receive() ([]byte, error) {
	data, err := ReadFrame(c.conn)
	if err != nil {
		return nil, err
	}

	return data, nil
}
