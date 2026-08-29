package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"mutasi-stok-service/internal/entity"
)

type Clients struct {
	gudangURL, produkURL, stokURL string
	http                          *http.Client
}

func New(g, p, s string) *Clients {
	return &Clients{gudangURL: g, produkURL: p, stokURL: s, http: &http.Client{Timeout: 8 * time.Second}}
}
func (c *Clients) call(ctx context.Context, method, endpoint string, payload, target any) error {
	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return fmt.Errorf("downstream status %d: %v", resp.StatusCode, out)
	}
	if target != nil {
		return json.NewDecoder(resp.Body).Decode(target)
	}
	return nil
}
func (c *Clients) GudangByID(ctx context.Context, id string) (entity.GudangInfo, error) {
	var out struct {
		Data entity.GudangInfo `json:"data"`
	}
	err := c.call(ctx, http.MethodGet, c.gudangURL+"/internal/gudang/by-id/"+url.PathEscape(id), nil, &out)
	return out.Data, err
}
func (c *Clients) GudangByUser(ctx context.Context, id string) ([]entity.GudangInfo, error) {
	var out struct {
		Data []entity.GudangInfo `json:"data"`
	}
	err := c.call(ctx, http.MethodGet, c.gudangURL+"/internal/gudang/by-user/"+url.PathEscape(id)+"/all", nil, &out)
	return out.Data, err
}
func (c *Clients) ProdukByID(ctx context.Context, id string) (entity.ProdukInfo, error) {
	var out struct {
		Data entity.ProdukInfo `json:"data"`
	}
	err := c.call(ctx, http.MethodGet, c.produkURL+"/internal/produk/by-id/"+url.PathEscape(id), nil, &out)
	return out.Data, err
}
func (c *Clients) Available(ctx context.Context, gudang, produk string) (int, error) {
	q := url.Values{"gudang_id": {gudang}, "produk_id": {produk}, "tanggal": {time.Now().Format("2006-01-02")}}
	var out struct {
		Data struct {
			Stok int `json:"stok_akhir_baik"`
		} `json:"data"`
	}
	err := c.call(ctx, http.MethodGet, c.stokURL+"/internal/stok/masuk-harian?"+q.Encode(), nil, &out)
	return out.Data.Stok, err
}
func (c *Clients) Transact(ctx context.Context, gudang, produk, jenis string, jumlah int, key string) error {
	var out struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	err := c.call(ctx, http.MethodPost, c.stokURL+"/internal/stok/transaksi", map[string]any{"gudang_id": gudang, "produk_id": produk, "tanggal": time.Now().Format("2006-01-02"), "jenis": jenis, "jumlah": jumlah, "keterangan": "operation_key=" + key}, &out)
	if err != nil {
		return err
	}
	if !out.Success {
		return fmt.Errorf("transaksi stok gagal: %s", out.Message)
	}
	return nil
}
