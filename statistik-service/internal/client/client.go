package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client — HTTP client ke gudang/produk/stok/order/mutasi-stok-service.
// Menggantikan raw SQL JOIN lintas-database yang sebelumnya langsung baca
// tabel milik service lain dari statistik-service. Semua agregasi (SUM,
// GROUP BY per tanggal/produk) dilakukan di sisi statistik-service (Go),
// bukan lagi di SQL.
type Client struct {
	gudangURL, produkURL, stokURL, orderURL, mutasiURL string
	http                                               *http.Client
}

func New(gudangURL, produkURL, stokURL, orderURL, mutasiURL string) *Client {
	return &Client{
		gudangURL: gudangURL, produkURL: produkURL, stokURL: stokURL,
		orderURL: orderURL, mutasiURL: mutasiURL,
		http: &http.Client{Timeout: 8 * time.Second},
	}
}

func (c *Client) getJSON(ctx context.Context, endpoint string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("downstream %s status %d", endpoint, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

func (c *Client) postJSON(ctx context.Context, endpoint string, payload, target any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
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
		return fmt.Errorf("downstream %s status %d", endpoint, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

func joinIDs(ids []string) string { return strings.Join(ids, ",") }

// ── gudang-service ────────────────────────────────────────────────────────

func (c *Client) GudangIDsByUserID(ctx context.Context, userID string) ([]string, error) {
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, c.gudangURL+"/internal/gudang/by-user/"+url.PathEscape(userID)+"/all", &out); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(out.Data))
	for _, g := range out.Data {
		ids = append(ids, g.ID)
	}
	return ids, nil
}

// GudangNames — map id -> nama untuk SEMUA gudang. Dipakai untuk label
// laporan (mis. "Dari <nama_gudang>"). Dataset benchmark kecil, jadi fetch
// semua sekali per request masih murah.
func (c *Client) GudangNames(ctx context.Context) (map[string]string, error) {
	var out struct {
		Data struct {
			Gudangs []struct {
				ID   string `json:"id"`
				Nama string `json:"nama"`
			} `json:"gudangs"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, c.gudangURL+"/internal/gudang/all", &out); err != nil {
		return nil, err
	}
	m := make(map[string]string, len(out.Data.Gudangs))
	for _, g := range out.Data.Gudangs {
		m[g.ID] = g.Nama
	}
	return m, nil
}

// ── produk-service ───────────────────────────────────────────────────────

type ProdukInfo struct {
	ID       string `json:"id"`
	Nama     string `json:"nama"`
	Kategori string `json:"kategori"`
	Kemasan  string `json:"kemasan"`
}

func (c *Client) ProdukByIDs(ctx context.Context, ids []string) (map[string]ProdukInfo, error) {
	if len(ids) == 0 {
		return map[string]ProdukInfo{}, nil
	}
	var out struct {
		Data map[string]ProdukInfo `json:"data"`
	}
	if err := c.postJSON(ctx, c.produkURL+"/internal/produk/by-ids", map[string][]string{"ids": ids}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ── stok-service ─────────────────────────────────────────────────────────

type StokMasukRow struct {
	GudangID       string `json:"GudangID"`
	ProdukID       string `json:"ProdukID"`
	Tanggal        string `json:"Tanggal"`
	JmlDariPabrik  int    `json:"JmlDariPabrik"`
	JmlDariMutasi  int    `json:"JmlDariMutasi"`
	ReturKonsumen  int    `json:"ReturKonsumen"`
	StokAkhirBaik  int    `json:"StokAkhirBaik"`
	StokAkhirRusak int    `json:"StokAkhirRusak"`
	TotalStokAkhir int    `json:"TotalStokAkhir"`
}

type StokKeluarRow struct {
	GudangID        string `json:"GudangID"`
	ProdukID        string `json:"ProdukID"`
	Tanggal         string `json:"Tanggal"`
	JmlPenjualan    int    `json:"JmlPenjualan"`
	JmlMutasiKeluar int    `json:"JmlMutasiKeluar"`
	CSR             int    `json:"CSR"`
	Promo           int    `json:"Promo"`
	Rusak           int    `json:"Rusak"`
	ReturKePabrik   int    `json:"ReturKePabrik"`
}

func (c *Client) StokMasukRange(ctx context.Context, gudangIDs []string, start, end string) ([]StokMasukRow, error) {
	var out struct {
		Data []StokMasukRow `json:"data"`
	}
	q := fmt.Sprintf("%s/internal/stok/masuk-range?gudang_ids=%s&start=%s&end=%s",
		c.stokURL, url.QueryEscape(joinIDs(gudangIDs)), start, end)
	if err := c.getJSON(ctx, q, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) StokKeluarRange(ctx context.Context, gudangIDs []string, start, end string) ([]StokKeluarRow, error) {
	var out struct {
		Data []StokKeluarRow `json:"data"`
	}
	q := fmt.Sprintf("%s/internal/stok/keluar-range?gudang_ids=%s&start=%s&end=%s",
		c.stokURL, url.QueryEscape(joinIDs(gudangIDs)), start, end)
	if err := c.getJSON(ctx, q, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

func (c *Client) StokMasukLatest(ctx context.Context, gudangIDs []string) ([]StokMasukRow, error) {
	var out struct {
		Data []StokMasukRow `json:"data"`
	}
	q := fmt.Sprintf("%s/internal/stok/masuk-latest?gudang_ids=%s", c.stokURL, url.QueryEscape(joinIDs(gudangIDs)))
	if err := c.getJSON(ctx, q, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ── order-service ────────────────────────────────────────────────────────

type OrderItemRow struct {
	OrderID    string  `json:"order_id"`
	GudangID   string  `json:"gudang_id"`
	ProdukID   string  `json:"produk_id"`
	Jumlah     int     `json:"jumlah"`
	Harga      float64 `json:"harga"`
	TotalHarga float64 `json:"total_harga_order"`
	Status     string  `json:"status"`
	CreatedAt  string  `json:"created_at"`
}

func (c *Client) OrderItemsRange(ctx context.Context, gudangIDs []string, start, end string, statuses []string) ([]OrderItemRow, error) {
	var out struct {
		Data []OrderItemRow `json:"data"`
	}
	q := fmt.Sprintf("%s/internal/order/items-range?gudang_ids=%s&start=%s&end=%s",
		c.orderURL, url.QueryEscape(joinIDs(gudangIDs)), start, end)
	if len(statuses) > 0 {
		q += "&statuses=" + url.QueryEscape(joinIDs(statuses))
	}
	if err := c.getJSON(ctx, q, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ── mutasi-stok-service ──────────────────────────────────────────────────

type MutasiRow struct {
	ID             string `json:"id"`
	Tanggal        string `json:"tanggal"`
	UserID         string `json:"user_id"`
	ProdukID       string `json:"produk_id"`
	GudangAsalID   string `json:"gudang_asal_id"`
	GudangTujuanID string `json:"gudang_tujuan_id"`
	Jumlah         int    `json:"jumlah"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

func (c *Client) MutasiRange(ctx context.Context, gudangIDs []string, start, end string) ([]MutasiRow, error) {
	var out struct {
		Data []MutasiRow `json:"data"`
	}
	q := fmt.Sprintf("%s/internal/mutasi/range?gudang_ids=%s&start=%s&end=%s",
		c.mutasiURL, url.QueryEscape(joinIDs(gudangIDs)), start, end)
	if err := c.getJSON(ctx, q, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
