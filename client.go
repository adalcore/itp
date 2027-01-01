package itp

type Client struct {
	conn Conn
}

func NewClient(conn Conn) *Client {
	return &Client{
		conn: conn,
	}
}

func (c *Client) request(endpoint string, method MessageMethod, payload any) (*Message, error) {
	if err := ValidateEndpoint(endpoint); err != nil {
		return nil, err
	}

	req, err := NewRequest(payload, method, endpoint)
	if err != nil {
		return nil, err
	}

	if err := c.conn.WriteMessage(req); err != nil {
		return nil, err
	}

	resp, err := c.conn.ReadMessage()
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (c *Client) Post(endpoint string, payload any) (*Message, error) {
	return c.request(endpoint, MessageMethodPost, payload)
}

func (c *Client) Get(endpoint string, payload any) (*Message, error) {
	return c.request(endpoint, MessageMethodGet, payload)
}
