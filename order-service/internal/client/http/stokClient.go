package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type StokHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewStokHTTPClient(baseURL string) *StokHTTPClient {
	return &StokHTTPClient{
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

type TransaksiStokResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// TransaksiStok - mirror gRPC TransaksiStok
func (c *StokHTTPClient) TransaksiStok(gudangID, produkID, tanggal, jenis string, jumlah int, keterangan string) (*TransaksiStokResult, error) {
	url := fmt.Sprintf("%s/internal/stok/transaksi", c.baseURL)
	body, err := json.Marshal(map[string]interface{}{
		"gudang_id":  gudangID,
		"produk_id":  produkID,
		"tanggal":    tanggal,
		"jenis":      jenis,
		"jumlah":     jumlah,
		"keterangan": keterangan,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("stok http client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("stok service error %d: %s", resp.StatusCode, string(b))
	}

	var result TransaksiStokResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("stok decode error: %w", err)
	}
	return &result, nil
}
