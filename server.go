package itp

import (
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
)

type Handler func(*Message) (*Message, error)

type Server struct {
	listener net.Listener
	gets     map[string]Handler
	posts    map[string]Handler
}

func NewServer(listener net.Listener) Server {
	return Server{
		listener: listener,
		gets:     map[string]Handler{},
		posts:    map[string]Handler{},
	}
}

func (s *Server) handleSingleRequest(conn *Conn) {
	defer conn.Close()

	req, err := conn.ReadMessage()
	if err != nil {
		log.Printf("ERROR: Failed to read message from client: %v\n", err)
		return
	}
	if err := req.Validate(); err != nil {
		log.Printf("ERROR: Invalid message from client: %v\n", err)
		return
	}

	if req.Type == MessageTypeRequest || req.Type == MessageTypePing {
		log.Printf("%s %s [%s] [%s] %+v\n", strings.ToTitle(string(req.Type)), req.ID, req.Endpoint, req.Method, req.Payload)

		var handlers *map[string]Handler
		if handlers = &s.gets; req.Method == MessageMethodPost {
			handlers = &s.posts
		}
		handler, ok := (*handlers)[req.Endpoint]
		if !ok {
			// 404 Not Found
			log.Printf("WARN: Unhandled request to '%s'\n", req.Endpoint)
			var data any
			if data = map[string]any{
				"error": "endpoint-not-found",
			}; req.Type == MessageTypePing {
				data = false
			}
			resp, err := NewResponse(req, data)
			if err != nil {
				log.Printf("ERROR: Failed to create response for client: %v\n", err)
			}
			if err := conn.WriteMessage(resp); err != nil {
				log.Printf("ERROR: Failed to send response to client: %v\n", err)
			}
			return
		}

		if req.Type == MessageTypePing {
			resp, err := NewResponse(req, true)
			if err != nil {
				log.Printf("ERROR: Failed to create response for client: %v\n", err)
			}
			if err := conn.WriteMessage(resp); err != nil {
				log.Printf("ERROR: Failed to send response to client: %v\n", err)
			}
			return
		}

		resp, err := handler(req)
		if err != nil {
			resp, err := NewResponse(req, map[string]any{
				"status": false,
				"error":  err.Error(),
			})
			if err != nil {
				log.Printf("ERROR: Failed to create response for client: %v\n", err)
			}
			if err := conn.WriteMessage(resp); err != nil {
				log.Printf("ERROR: Failed to send response to client: %v\n", err)
			}
			return
		}

		if err := conn.WriteMessage(resp); err != nil {
			log.Printf("ERROR: Failed to send response to client: %v\n", err)
		}
	}
}

func (s *Server) Close() {
	s.listener.Close()
}

func (s *Server) Serve() {
	for {
		c, err := s.listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				log.Printf("INFO: Server stopped")
			} else {
				log.Printf("WARN: Failed to accept new connection: %+v", err)
			}
			break
		}
		conn := NewConn(c)

		go s.handleSingleRequest(conn)
	}
}

func (s *Server) Get(endpoint string, handler Handler) error {
	if err := ValidateEndpoint(endpoint); err != nil {
		return err
	}

	_, present := s.gets[endpoint]
	if present {
		return fmt.Errorf("Handler for endpoint '%s' already exists", endpoint)
	}

	s.gets[endpoint] = handler

	return nil
}

func (s *Server) Post(endpoint string, handler Handler) error {
	if err := ValidateEndpoint(endpoint); err != nil {
		return err
	}

	_, present := s.posts[endpoint]
	if present {
		return fmt.Errorf("Handler for endpoint '%s' already exists", endpoint)
	}

	s.posts[endpoint] = handler

	return nil
}
