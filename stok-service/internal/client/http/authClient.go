package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"stok-service/internal/dto"
	"stok-service/internal/service"
)

type authHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAuthHTTPClient(baseURL string) service.AuthClient {
	return &authHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *authHTTPClient) ValidateToken(token string) (*dto.AuthInfo, error) {
	body, _ := json.Marshal(map[string]string{"token": token})
	url := fmt.Sprintf("%s/internal/auth/validate", c.baseURL)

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
		Data struct {
			UserID string `json:"user_id"`
			Role   string `json:"role"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("auth decode error: %w", err)
	}

	return &dto.AuthInfo{
		UserID: result.Data.UserID,
		Role:   result.Data.Role,
	}, nil
}
