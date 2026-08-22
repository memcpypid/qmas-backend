package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type EcommerceUserInfo struct {
	NamaDepan    string `json:"nama_depan"`
	NamaBelakang string `json:"nama_belakang"`
	NoWA         string `json:"no_wa"`
	Email        string `json:"email"`
}

type AuthEcommerceClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAuthEcommerceClient(baseURL string) *AuthEcommerceClient {
	return &AuthEcommerceClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *AuthEcommerceClient) GetUsersByDataUserIDs(ids []string) (map[string]*EcommerceUserInfo, error) {
	if len(ids) == 0 {
		return map[string]*EcommerceUserInfo{}, nil
	}
	url := fmt.Sprintf("%s/internal/ecommerce-user/by-ids", c.baseURL)
	body, err := json.Marshal(map[string][]string{"ids": ids})
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("auth http client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("auth service error %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		Data map[string]*EcommerceUserInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("auth decode error: %w", err)
	}
	return result.Data, nil
}
