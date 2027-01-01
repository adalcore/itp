package itp

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"unicode"
	"uuid"
)

type Conn struct {
	conn net.Conn
}

type Message struct {
	Type     MessageType     `json:"type"`
	NodeID   string          `json:"nodeId"`
	Method   MessageMethod   `json:"method,omitempty"`
	ID       string          `json:"id,omitempty"`
	Endpoint string          `json:"endpoint,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
}

type MessageType string
type MessageMethod string

const (
	MessageTypeRequest  MessageType = "request"
	MessageTypeResponse MessageType = "response"
	MessageTypeEvent    MessageType = "event"
	MessageTypePing     MessageType = "ping"
)

const (
	MessageMethodGet  MessageMethod = "get"
	MessageMethodPost MessageMethod = "post"
)

func NewConn(conn net.Conn) *Conn {
	return &Conn{
		conn: conn,
	}
}

func (c *Conn) Close() {
	c.conn.Close()
}

func NewRequest(payload any, method MessageMethod, endpoint string) (*Message, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return &Message{
		Type:     MessageTypeRequest,
		ID:       uuid.NewV4().String(),
		Method:   method,
		Endpoint: endpoint,
		Payload:  data,
	}, nil
}

func NewResponse(req *Message, payload any) (*Message, error) {
	if req.Type != MessageTypeRequest {
		panic(fmt.Errorf("Request expected to build a response from"))
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return &Message{
		Type:    MessageTypeResponse,
		ID:      req.ID,
		Payload: data,
	}, nil
}

func ValidateEndpoint(endpoint string) error {
	if endpoint[0] != '/' {
		return fmt.Errorf("Endpoint must start with '/'")
	}

	elements := strings.Split(endpoint, "/")

	for _, element := range elements {
		for _, r := range element {
			if !unicode.IsLetter(r) {
				return fmt.Errorf("Invalid character '%c' found in endpoint", r)
			}
		}
	}

	return nil
}

func (m *Message) Validate() error {
	types := []string{string(MessageTypeRequest), string(MessageTypeResponse), string(MessageTypeEvent)}
	if !slices.Contains(types, string(m.Type)) {
		return fmt.Errorf("Invalid message type: %s", m.Type)
	}

	if len(m.ID) == 0 {
		return fmt.Errorf("Required 'id' field is missing")
	}

	if m.Type == MessageTypeRequest {
		if len(m.Method) == 0 {
			return fmt.Errorf("Request requires 'method' field present")
		}
		if len(m.Endpoint) == 0 {
			return fmt.Errorf("Request requires 'endpoint' field present")
		}

		methods := []string{string(MessageMethodGet), string(MessageMethodPost)}
		if !slices.Contains(methods, string(m.Method)) {
			return fmt.Errorf("Invalid message method: %s", m.Method)
		}

		if err := ValidateEndpoint(m.Endpoint); err != nil {
			return err
		}
	} else {
		if len(m.Method) != 0 {
			return fmt.Errorf("Field 'method' is only supported by requests")
		}
		if len(m.Endpoint) != 0 {
			return fmt.Errorf("Field 'endpoint' is only supported by requests")
		}
	}

	return nil
}

func (conn *Conn) ReadMessage() (*Message, error) {
	rawLen := make([]byte, 4)
	n, err := io.ReadFull(conn.conn, rawLen)
	if err != nil {
		return nil, err
	}
	if n != len(rawLen) {
		return nil, fmt.Errorf("Failed to read exactly %d bytes", len(rawLen))
	}
	msgLength := binary.BigEndian.Uint32(rawLen)

	data := make([]byte, msgLength)
	n, err = io.ReadFull(conn.conn, data)
	if err != nil {
		return nil, err
	}
	if n != int(msgLength) {
		return nil, fmt.Errorf("Failed to read complete data")
	}

	var parsed Message
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	return &parsed, nil
}

func (conn *Conn) WriteMessage(message *Message) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	rawLen := make([]byte, 4)
	binary.BigEndian.PutUint32(rawLen, uint32(len(data)))
	n, err := conn.conn.Write(rawLen)
	if err != nil {
		return err
	}
	if n != len(rawLen) {
		return fmt.Errorf("Failed to write %d bytes of length", len(rawLen))
	}

	n, err = conn.conn.Write(data)
	if err != nil {
		return err
	}
	if n != len(data) {
		return fmt.Errorf("Failed to write complete data")
	}

	return nil
}
