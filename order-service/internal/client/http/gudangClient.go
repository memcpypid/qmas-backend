package httpclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type GudangInfo struct {
	ID        string `json:"id"`
	Nama      string `json:"nama"`
	Alamat    string `json:"alamat"`
	DaerahID  string `json:"daerah_id"`
	WilayahID string `json:"wilayah_id"`
	Aktif     bool   `json:"aktif"`
}

type GudangHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewGudangHTTPClient(baseURL string) *GudangHTTPClient {
	return &GudangHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        200,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
				DialContext: (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			},
		},
	}
}

// GetGudangByID - mirror gRPC GetGudangByID
func (c *GudangHTTPClient) GetGudangByID(id string) (*GudangInfo, error) {
	url := fmt.Sprintf("%s/internal/gudang/by-id/%s", c.baseURL, id)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("gudang http client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gudang service error %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		Data GudangInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("gudang decode error: %w", err)
	}
	return &result.Data, nil
}
