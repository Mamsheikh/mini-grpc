package rpc

import "fmt"

type HandlerFunc func(payload []byte) ([]byte, error)

type Registry struct {
	methods map[string]HandlerFunc
}

func NewRegistry() *Registry {
	return &Registry{
		methods: make(map[string]HandlerFunc),
	}
}

func (r *Registry) Register(service, method string, handler HandlerFunc) {
	key := fmt.Sprintf("%s.%s", service, method)
	r.methods[key] = handler
}

func (r *Registry) Get(service, method string) (HandlerFunc, bool) {
	key := fmt.Sprintf("%s.%s", service, method)
	h, ok := r.methods[key]
	return h, ok
}
