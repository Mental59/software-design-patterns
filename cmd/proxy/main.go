package main

import "fmt"

type Server interface {
	handleRequest(url string, method string) (int, string)
}

type Application struct{}

func (a *Application) handleRequest(url string, method string) (int, string) {
	if url == "api/users" && method == "GET" {
		return 200, "OK"
	}

	if url == "api/users" && method == "POST" {
		return 201, "CREATED"
	}

	return 404, "NOT FOUND"
}

type ServerProxy struct {
	server      Server
	limitMap    map[string]uint
	maxRequests uint
}

func (p *ServerProxy) handleRequest(url string, method string) (int, string) {
	limitKey := fmt.Sprintf("%s-%s", method, url)

	if _, ok := p.limitMap[limitKey]; !ok {
		p.limitMap[limitKey] = 0
	}

	if p.limitMap[limitKey]+1 > p.maxRequests {
		return 403, "Not Allowed"
	}

	p.limitMap[limitKey] += 1

	httpCode, message := p.server.handleRequest(url, method)

	return httpCode, message
}

type LoggingDecorator struct {
	server Server
}

func (d *LoggingDecorator) handleRequest(url string, method string) (int, string) {
	fmt.Printf("Incoming request: method=%s, url=%s\n", method, url)
	httpCode, message := d.server.handleRequest(url, method)
	fmt.Printf("Response: httpCode=%d, message=%s\n", httpCode, message)
	return httpCode, message
}

func NewServer() Server {
	return &LoggingDecorator{
		server: &ServerProxy{
			server:      &Application{},
			limitMap:    make(map[string]uint),
			maxRequests: 2,
		},
	}
}

func main() {
	server := NewServer()

	server.handleRequest("api/users", "GET")
	server.handleRequest("api/users", "GET")
	server.handleRequest("api/users", "GET")

	server.handleRequest("api/users", "POST")
	server.handleRequest("api/users", "POST")
	server.handleRequest("api/users", "POST")
	server.handleRequest("api/users", "POST")

	server.handleRequest("api/users", "PATCH")
}
