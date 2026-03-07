package transport

import (
	"encoding/binary"
	"io"
	"net"
)

const headerSize = 4

func WriteFrame(conn net.Conn, data []byte) error {
	header := make([]byte, headerSize)
	length := len(data)

	binary.BigEndian.PutUint32(header[0:4], uint32(length))
	header = append(header, data...)

	_, err := conn.Write(header)
	return err
}

func ReadFrame(conn net.Conn) ([]byte, error) {
	header := make([]byte, headerSize)

	_, err := io.ReadFull(conn, header)
	if err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint32(header)

	payload := make([]byte, length)
	_, err = io.ReadFull(conn, payload)
	if err != nil {
		return nil, err
	}

	return payload, nil
}
