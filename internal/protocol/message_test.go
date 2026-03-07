package protocol

import (
	"bytes"
	"testing"
)

func TestRequest_RoundTrip(t *testing.T) {
	req := &Request{
		RequestID:   1,
		ServiceName: "Calculator",
		MethodName:  "Add",
		Payload:     []byte(`{"a": 5, "b": 3}`),
	}

	encoded := req.Encode()
	decoded, err := DecodeRequest(encoded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if req.RequestID != decoded.RequestID ||
		req.ServiceName != decoded.ServiceName ||
		req.MethodName != decoded.MethodName ||
		!bytes.Equal([]byte(req.Payload), []byte(decoded.Payload)) {
		t.Errorf("mismatch after decode")
	}
}

func TestResponse_RoundTrip(t *testing.T) {
	res := &Response{
		RequestID: 2,
		Status:    OK,
		Payload:   []byte(`{"sum": 8}`),
	}

	encoded := res.Encode()
	decoded, err := DecodeResponse(encoded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.RequestID != decoded.RequestID ||
		res.Status != decoded.Status ||
		!bytes.Equal([]byte(res.Payload), []byte(decoded.Payload)) {
		t.Errorf("mismatch after decode")
	}
}
