package productclient

import (
	"ProductCartService/pkg/limiter"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type Client struct {
	Token      string
	BaseURL    string
	ClientHTTP *http.Client
	limiter    *limiter.Limiter
}

func NewClient(url string, token string) *Client {
	c := &Client{
		Token:      token,
		BaseURL:    url,
		ClientHTTP: &http.Client{},
		limiter:    limiter.NewLimiter(10),
	}

	c.limiter.Start()
	return c

}

type ClientRequest struct {
	Token string `json:"token"`
	Sku   int64  `json:"sku"`
}

type ClientResponse struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

func (c *Client) Stop() {
	if c.limiter != nil {
		c.limiter.Stop()
	}
}

func (c *Client) GetProductInfo(ctx context.Context, sku int64) (*ClientResponse, error) {
	err := c.limiter.Wait(ctx)
	if err != nil {
		return nil, err
	}
	url := c.BaseURL + "/get_product"
	clientRequest := ClientRequest{
		Token: c.Token,
		Sku:   sku,
	}

	clientRequestBytes, err := json.Marshal(clientRequest)
	if err != nil {
		return nil, errors.New("fail to marshal")
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(clientRequestBytes))
	if err != nil {
		return nil, errors.New("fail to new request")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.ClientHTTP.Do(req)
	if err != nil {
		return nil, errors.New("fail to do request")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("product not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("product service status != 200")
	}

	var responseClient ClientResponse
	err = json.NewDecoder(resp.Body).Decode(&responseClient)
	if err != nil {
		return nil, errors.New("fail to decode")
	}

	return &responseClient, nil
}
