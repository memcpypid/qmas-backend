package service

import (
	"checkout-service/internal/client"
	"checkout-service/internal/entity"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"sort"
	"time"
)

type Service struct {
	redis   *redis.Client
	clients *client.Clients
	ttl     time.Duration
}

func New(r *redis.Client, c *client.Clients) *Service {
	return &Service{redis: r, clients: c, ttl: time.Hour}
}
func key(user string) string { return "checkout:" + user }
func (s *Service) Create(ctx context.Context, user string, inputs []entity.CheckoutItemInput) ([]entity.CheckoutItem, error) {
	if user == "" {
		return nil, errors.New("user tidak valid")
	}
	if len(inputs) == 0 {
		return nil, errors.New("checkout harus memiliki item")
	}
	ids := make([]string, 0, len(inputs))
	seen := map[string]bool{}
	quantities := map[string]int{}
	gudangs := map[string]entity.GudangInfo{}
	for _, it := range inputs {
		if !seen[it.ProdukID] {
			ids = append(ids, it.ProdukID)
			seen[it.ProdukID] = true
		}
		quantities[it.GudangID+":"+it.ProdukID] += it.Quantity
		if _, ok := gudangs[it.GudangID]; !ok {
			g, err := s.clients.GudangByID(ctx, it.GudangID)
			if err != nil {
				return nil, fmt.Errorf("gudang %s tidak ditemukan", it.GudangID)
			}
			if !g.Aktif {
				return nil, fmt.Errorf("gudang %s tidak aktif", g.Nama)
			}
			gudangs[it.GudangID] = g
		}
	}
	products, err := s.clients.ProdukByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(products) != len(ids) {
		return nil, errors.New("sebagian produk tidak lagi tersedia")
	}
	for combined, qty := range quantities {
		for _, it := range inputs {
			if it.GudangID+":"+it.ProdukID != combined {
				continue
			}
			available, e := s.clients.Available(ctx, it.GudangID, it.ProdukID)
			if e != nil {
				return nil, e
			}
			if available < qty {
				return nil, fmt.Errorf("stok %s tidak mencukupi: %d/%d", products[it.ProdukID].Nama, available, qty)
			}
			break
		}
	}
	items := make([]entity.CheckoutItem, 0, len(inputs))
	for _, it := range inputs {
		p := products[it.ProdukID]
		g := gudangs[it.GudangID]
		items = append(items, entity.CheckoutItem{ProdukID: it.ProdukID, NamaProduk: p.Nama, KodeSKU: p.KodeSKU, Kemasan: p.Kemasan, Satuan: p.Satuan, JumlahIsi: p.JumlahIsi, Kategori: p.Kategori, FotoProduk: p.FotoProduk, GudangID: it.GudangID, NamaGudang: g.Nama, Quantity: it.Quantity, Harga: p.Harga, Subtotal: p.Harga * float64(it.Quantity), KeranjangID: it.KeranjangID, KeranjangItemID: it.KeranjangItemID})
	}
	data, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	if err = s.redis.Set(ctx, key(user), data, s.ttl).Err(); err != nil {
		return nil, err
	}
	return items, nil
}
func (s *Service) Get(ctx context.Context, user string) (entity.CheckoutResponse, error) {
	raw, err := s.redis.Get(ctx, key(user)).Bytes()
	if err == redis.Nil {
		return entity.CheckoutResponse{}, errors.New("checkout tidak ditemukan")
	}
	if err != nil {
		return entity.CheckoutResponse{}, err
	}
	var items []entity.CheckoutItem
	if err = json.Unmarshal(raw, &items); err != nil {
		return entity.CheckoutResponse{}, err
	}
	grouped := map[string]*entity.GudangGroup{}
	var total float64
	for _, it := range items {
		g, ok := grouped[it.GudangID]
		if !ok {
			info, e := s.clients.GudangByID(ctx, it.GudangID)
			if e != nil {
				info = entity.GudangInfo{ID: it.GudangID, Nama: it.NamaGudang}
			}
			g = &entity.GudangGroup{GudangID: it.GudangID, NamaGudang: it.NamaGudang, Gudang: info, Items: []entity.CheckoutItem{}}
			grouped[it.GudangID] = g
		}
		g.Items = append(g.Items, it)
		total += it.Subtotal
	}
	ids := make([]string, 0, len(grouped))
	for id := range grouped {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]*entity.GudangGroup, 0, len(ids))
	for _, id := range ids {
		result = append(result, grouped[id])
	}
	return entity.CheckoutResponse{Checkout: result, GrandTotal: total}, nil
}
func (s *Service) Clear(ctx context.Context, user string) error {
	return s.redis.Del(ctx, key(user)).Err()
}
