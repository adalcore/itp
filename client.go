package itp

import (
	"net"

	"github.com/adalcore/itp"
)

type Client struct {
	network string
}

func NewClient(network string) *Client {
	return &Client{
		network: network,
	}
}

func (c *Client) request(conn itp.Conn, endpoint string, method MessageMethod, payload any) (*Message, error) {
	if err := ValidateEndpoint(endpoint); err != nil {
		return nil, err
	}

	req, err := NewRequest(payload, method, endpoint)
	if err != nil {
		return nil, err
	}

	if err := conn.WriteMessage(req); err != nil {
		return nil, err
	}

	resp, err := conn.ReadMessage()
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (c *Client) Post(address, endpoint string, payload any) (*Message, error) {
	conn, err := net.Dial(c.network, address)
	if err != nil {
		return nil, err
	}
	iConn := itp.NewConn(conn)
	return c.request(iConn, endpoint, MessageMethodPost, payload)
}

func (c *Client) Get(address, endpoint string, payload any) (*Message, error) {
	conn, err := net.Dial(c.network, address)
	if err != nil {
		return nil, err
	}
	iConn := itp.NewConn(conn)
	return c.request(iConn, endpoint, MessageMethodGet, payload)
}
