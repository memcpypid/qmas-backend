package httpclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"stok-service/internal/dto"
	"stok-service/internal/service"
)

type gudangHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewGudangHTTPClient(baseURL string) service.GudangClient {
	return &gudangHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

type gudangResponse struct {
	Data struct {
		ID        string `json:"id"`
		Nama      string `json:"nama"`
		Alamat    string `json:"alamat"`
		DaerahID  string `json:"daerah_id"`
		WilayahID string `json:"wilayah_id"`
		Aktif     bool   `json:"aktif"`
	} `json:"data"`
}

func (c *gudangHTTPClient) GetGudangByID(id string) (*dto.GudangInfo, error) {
	return c.fetch(fmt.Sprintf("%s/internal/gudang/by-id/%s", c.baseURL, id))
}

func (c *gudangHTTPClient) GetGudangByUserID(userID string) (*dto.GudangInfo, error) {
	return c.fetch(fmt.Sprintf("%s/internal/gudang/by-user/%s", c.baseURL, userID))
}

func (c *gudangHTTPClient) fetch(url string) (*dto.GudangInfo, error) {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("gudang http client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gudang service error %d: %s", resp.StatusCode, string(body))
	}

	var result gudangResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("gudang decode error: %w", err)
	}

	return &dto.GudangInfo{
		ID:        result.Data.ID,
		Nama:      result.Data.Nama,
		Alamat:    result.Data.Alamat,
		DaerahID:  result.Data.DaerahID,
		WilayahID: result.Data.WilayahID,
		Aktif:     result.Data.Aktif,
	}, nil
}
