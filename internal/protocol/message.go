package protocol

import (
	"encoding/binary"
	"fmt"
)

type StatusType uint8

const (
	OK                 StatusType = 0x00
	ERROR              StatusType = 0x01
	requestHeaderSize             = 10
	responseHeaderSize            = 9
)

type Request struct {
	RequestID   uint32
	ServiceName string
	MethodName  string
	Payload     []byte
}

// Request:
// [4 bytes: request ID][1 byte: service len][1 byte: method len]
// [4 bytes: payload len][N bytes: service][M bytes: method]
// [P bytes: payload]
func (r *Request) Encode() []byte {
	pkt := make([]byte, requestHeaderSize)

	serviceNameBytes := []byte(r.ServiceName)
	methodNameBytes := []byte(r.MethodName)

	binary.BigEndian.PutUint32(pkt[0:4], uint32(r.RequestID))
	pkt[4] = uint8(len(serviceNameBytes))
	pkt[5] = uint8(len(methodNameBytes))

	binary.BigEndian.PutUint32(pkt[6:10], uint32(len(r.Payload)))

	pkt = append(pkt, serviceNameBytes...)
	pkt = append(pkt, methodNameBytes...)
	pkt = append(pkt, r.Payload...)

	return pkt
}

func DecodeRequest(data []byte) (*Request, error) {
	if len(data) < requestHeaderSize {
		return nil, fmt.Errorf("request header too short")
	}

	requestID := int(binary.BigEndian.Uint32(data[0:4]))
	serviceNameLen := int(data[4])
	methodNameLen := int(data[5])
	payloadLen := int(binary.BigEndian.Uint32(data[6:10]))

	expectedLen := requestHeaderSize + serviceNameLen + methodNameLen + payloadLen
	if len(data) < expectedLen {
		return nil, fmt.Errorf("incomplete request packet")
	}

	req := &Request{
		RequestID:   uint32(requestID),
		ServiceName: string(data[requestHeaderSize : requestHeaderSize+serviceNameLen]),
		MethodName:  string(data[requestHeaderSize+serviceNameLen : requestHeaderSize+serviceNameLen+methodNameLen]),
		Payload:     data[requestHeaderSize+serviceNameLen+methodNameLen : expectedLen],
	}

	return req, nil

}

type Response struct {
	RequestID uint32
	Status    StatusType
	Payload   []byte
}

// Response:
// [4 bytes: request ID][1 byte: status][4 bytes: payload len][N bytes: payload]
func (r *Response) Encode() []byte {
	pkt := make([]byte, responseHeaderSize)

	binary.BigEndian.PutUint32(pkt[0:4], uint32(r.RequestID))
	pkt[4] = byte(r.Status)

	binary.BigEndian.PutUint32(pkt[5:9], uint32(len(r.Payload)))

	pkt = append(pkt, r.Payload...)

	return pkt
}

func DecodeResponse(data []byte) (*Response, error) {
	if len(data) < responseHeaderSize {
		return nil, fmt.Errorf("response packet too short")
	}

	requestID := int(binary.BigEndian.Uint32(data[0:4]))
	status := int(data[4])

	payloadLen := int(binary.BigEndian.Uint32(data[5:9]))
	expectedLen := responseHeaderSize + payloadLen
	if len(data) < expectedLen {
		return nil, fmt.Errorf("response ")
	}

	resp := &Response{
		RequestID: uint32(requestID),
		Status:    StatusType(status),
		Payload:   data[responseHeaderSize:expectedLen],
	}

	return resp, nil

}
