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

type ProdukInfo struct {
	ID         string   `json:"id"`
	Nama       string   `json:"nama"`
	KodeSku    string   `json:"kode_sku"`
	Kemasan    string   `json:"kemasan"`
	Satuan     string   `json:"satuan"`
	Kategori   string   `json:"kategori"`
	JumlahIsi  int32    `json:"jumlah_isi"`
	Harga      float64  `json:"harga"`
	FotoProduk []string `json:"foto_produk"`
}

type ProdukHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewProdukHTTPClient(baseURL string) *ProdukHTTPClient {
	return &ProdukHTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        200,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
				DialContext: (&net.Dialer{
					Timeout:   5 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
			},
		},
	}
}

// GetProdukByIDList - mirror gRPC GetProdukByIDList, returns map[produkID]*ProdukInfo
func (c *ProdukHTTPClient) GetProdukByIDList(ids []string) (map[string]*ProdukInfo, error) {
	if len(ids) == 0 {
		return map[string]*ProdukInfo{}, nil
	}
	url := fmt.Sprintf("%s/internal/produk/by-ids", c.baseURL)
	body, err := json.Marshal(map[string][]string{"ids": ids})
	if err != nil {
		return nil, fmt.Errorf("marshal error: %w", err)
	}
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("produk http client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("produk service error %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		Data map[string]*ProdukInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("produk decode error: %w", err)
	}
	return result.Data, nil
}
