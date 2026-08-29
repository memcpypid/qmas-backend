package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"purchase-order-service/internal/port"
	"time"
)

type httpClients struct {
	gudangURL, produkURL, stokURL string
	client                        *http.Client
}

func NewHTTP(gudangURL, produkURL, stokURL string) *httpClients {
	return &httpClients{gudangURL: gudangURL, produkURL: produkURL, stokURL: stokURL, client: &http.Client{Timeout: 8 * time.Second}}
}

func (c *httpClients) get(ctx context.Context, endpoint string, target any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("downstream status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
func (c *httpClients) post(ctx context.Context, endpoint string, payload any, target any) error {
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		var e map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return fmt.Errorf("downstream status %d: %v", resp.StatusCode, e)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
func (c *httpClients) ByID(ctx context.Context, id string) (port.Gudang, error) {
	var out struct {
		Data port.Gudang `json:"data"`
	}
	err := c.get(ctx, c.gudangURL+"/internal/gudang/by-id/"+url.PathEscape(id), &out)
	return out.Data, err
}
func (c *httpClients) ByUserID(ctx context.Context, id string) (port.Gudang, error) {
	var out struct {
		Data port.Gudang `json:"data"`
	}
	err := c.get(ctx, c.gudangURL+"/internal/gudang/by-user/"+url.PathEscape(id), &out)
	return out.Data, err
}
func (c *httpClients) ByUserIDs(ctx context.Context, id string) ([]port.Gudang, error) {
	var out struct {
		Data []port.Gudang `json:"data"`
	}
	err := c.get(ctx, c.gudangURL+"/internal/gudang/by-user/"+url.PathEscape(id)+"/all", &out)
	return out.Data, err
}
func (c *httpClients) ByIDs(ctx context.Context, ids []string) (map[string]port.Produk, error) {
	var out struct {
		Data map[string]port.Produk `json:"data"`
	}
	err := c.post(ctx, c.produkURL+"/internal/produk/by-ids", map[string]any{"ids": ids}, &out)
	return out.Data, err
}
func (c *httpClients) PricesByCategory(ctx context.Context, category string, ids []string) (map[string]float64, error) {
	var out struct {
		Data map[string]float64 `json:"data"`
	}
	err := c.post(ctx, c.produkURL+"/internal/harga-kategori/by-category", map[string]any{"category": category, "ids": ids}, &out)
	return out.Data, err
}
func (c *httpClients) Available(ctx context.Context, gudangID, produkID string) (int, error) {
	q := url.Values{"gudang_id": {gudangID}, "produk_id": {produkID}, "tanggal": {time.Now().Format("2006-01-02")}}
	var out struct {
		Data struct {
			Stok int `json:"stok_akhir_baik"`
		} `json:"data"`
	}
	err := c.get(ctx, c.stokURL+"/internal/stok/masuk-harian?"+q.Encode(), &out)
	return out.Data.Stok, err
}
func (c *httpClients) Transact(ctx context.Context, gudangID, produkID, jenis string, jumlah int, operationKey string) error {
	var out struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	err := c.post(ctx, c.stokURL+"/internal/stok/transaksi", map[string]any{"gudang_id": gudangID, "produk_id": produkID, "tanggal": time.Now().Format("2006-01-02"), "jenis": jenis, "jumlah": jumlah, "keterangan": "operation_key=" + operationKey}, &out)
	if err != nil {
		return err
	}
	if !out.Success {
		return fmt.Errorf("transaksi stok gagal: %s", out.Message)
	}
	return nil
}
func (c *httpClients) Transfer(ctx context.Context, asal, tujuan string, items []port.TransferItem, operationKey string) error {
	var out struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	err := c.post(ctx, c.stokURL+"/internal/stok/transfer-mutasi", map[string]any{"operation_key": operationKey, "gudang_asal_id": asal, "gudang_tujuan_id": tujuan, "items": items}, &out)
	if err != nil {
		return err
	}
	if !out.Success {
		return errors.New(out.Message)
	}
	return nil
}
