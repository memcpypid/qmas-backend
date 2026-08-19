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

type produkHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewProdukHTTPClient(baseURL string) service.ProdukClient {
	return &produkHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

type produkData struct {
	ID         string   `json:"id"`
	Nama       string   `json:"nama"`
	KodeSKU    string   `json:"kode_sku"`
	Kemasan    string   `json:"kemasan"`
	JumlahIsi  int      `json:"jumlah_isi"`
	Satuan     string   `json:"satuan"`
	Deskripsi  string   `json:"deskripsi"`
	Kategori   string   `json:"kategori"`
	Harga      float64  `json:"harga"`
	FotoProduk []string `json:"foto_produk"`
}

func (c *produkHTTPClient) GetProdukByID(id string) (*dto.ProdukInfo, error) {
	url := fmt.Sprintf("%s/internal/produk/by-id/%s", c.baseURL, id)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("produk http client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("produk service error %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data produkData `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("produk decode error: %w", err)
	}
	return toDomainProduk(result.Data), nil
}

func (c *produkHTTPClient) GetProdukByIDList(ids []string) (map[string]*dto.ProdukInfo, error) {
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
		Data map[string]produkData `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("produk decode error: %w", err)
	}

	out := make(map[string]*dto.ProdukInfo, len(result.Data))
	for id, p := range result.Data {
		out[id] = toDomainProduk(p)
	}
	return out, nil
}

func toDomainProduk(p produkData) *dto.ProdukInfo {
	return &dto.ProdukInfo{
		ID:         p.ID,
		Nama:       p.Nama,
		KodeSKU:    p.KodeSKU,
		Kemasan:    p.Kemasan,
		JumlahIsi:  p.JumlahIsi,
		Satuan:     p.Satuan,
		Deskripsi:  p.Deskripsi,
		Kategori:   p.Kategori,
		Harga:      p.Harga,
		FotoProduk: p.FotoProduk,
	}
}
