package cache

import (
	"encoding/json"
	"fmt"
	"stok-service/config"
	"stok-service/produk-service/proto"
	"time"
)

func GetProdukFromCache(produkID string) (*proto.ProdukResponse, bool) {
	key := fmt.Sprintf("produk:%s", produkID)
	val, err := config.RedisClient.Get(config.RedisCtx, key).Result()
	if err != nil {
		return nil, false
	}

	var p proto.ProdukResponse
	if err := json.Unmarshal([]byte(val), &p); err != nil {
		return nil, false
	}
	return &p, true
}

func SetProdukToCache(produk *proto.ProdukResponse) {
	key := fmt.Sprintf("produk:%s", produk.Id)
	val, _ := json.Marshal(produk)
	config.RedisClient.Set(config.RedisCtx, key, val, 10*time.Minute)
}

// Key format: stok:<produkID>:<gudangID>
func GetStokFromCache(produkID, gudangID string) (int, bool) {
	key := fmt.Sprintf("stok:%s:%s", produkID, gudangID)
	val, err := config.RedisClient.Get(config.RedisCtx, key).Result()
	if err != nil {
		return 0, false
	}

	var stok int
	if err := json.Unmarshal([]byte(val), &stok); err != nil {
		return 0, false
	}
	return stok, true
}

func SetStokToCache(produkID, gudangID string, stok int) {
	key := fmt.Sprintf("stok:%s:%s", produkID, gudangID)
	val, _ := json.Marshal(stok)
	config.RedisClient.Set(config.RedisCtx, key, val, 5*time.Minute) // cache 5 menit
}

func InvalidateStokCache(produkID, gudangID string) {
	key := fmt.Sprintf("stok:%s:%s", produkID, gudangID)
	config.RedisClient.Del(config.RedisCtx, key)
}
