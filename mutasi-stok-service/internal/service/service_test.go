package service

import (
	"context"
	"mutasi-stok-service/internal/entity"
	"testing"
)

type stubProvider struct {
	gudangs map[string]entity.GudangInfo
	owned   []entity.GudangInfo
	stok    int
}

func (p *stubProvider) GudangByID(ctx context.Context, id string) (entity.GudangInfo, error) {
	return p.gudangs[id], nil
}
func (p *stubProvider) GudangByUser(ctx context.Context, userID string) ([]entity.GudangInfo, error) {
	return p.owned, nil
}
func (p *stubProvider) ProdukByID(ctx context.Context, id string) (entity.ProdukInfo, error) {
	return entity.ProdukInfo{ID: id}, nil
}
func (p *stubProvider) Available(ctx context.Context, gudangID, produkID string) (int, error) {
	return p.stok, nil
}
func (p *stubProvider) Transact(ctx context.Context, gudangID, produkID, jenis string, jumlah int, key string) error {
	return nil
}

func TestStatusFlowCompatible(t *testing.T) {
	got := []string{entity.StatusPending, entity.StatusDiproses, entity.StatusDikirim, entity.StatusDiterima}
	want := []string{"PENDING", "DIPROSES", "DIKIRIM", "DITERIMA"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("status[%d] = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestContainsGudang(t *testing.T) {
	list := []entity.GudangInfo{{ID: "gudang-a"}, {ID: "gudang-b"}}
	if !contains(list, "gudang-b") || contains(list, "gudang-c") {
		t.Fatal("validasi kepemilikan gudang salah")
	}
}

func TestCreateHanyaAntarPerwakilan(t *testing.T) {
	userID := "11111111-1111-1111-1111-111111111111"
	produkID := "22222222-2222-2222-2222-222222222222"
	asalID := "33333333-3333-3333-3333-333333333333"
	tujuanID := "44444444-4444-4444-4444-444444444444"

	tests := []struct {
		name          string
		asalTipe      string
		tujuanTipe    string
		wantErrSubstr string
	}{
		{"marketing ke perwakilan ditolak", "MARKETING", "PERWAKILAN", "mutasi stok hanya diizinkan antar gudang perwakilan"},
		{"pabrik ke marketing ditolak", "PABRIK", "MARKETING", "mutasi stok hanya diizinkan antar gudang perwakilan"},
		{"perwakilan ke perwakilan diizinkan lewat validasi tipe", "PERWAKILAN", "PERWAKILAN", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &stubProvider{
				gudangs: map[string]entity.GudangInfo{
					asalID:   {ID: asalID, Aktif: true, Tipe: tt.asalTipe},
					tujuanID: {ID: tujuanID, Aktif: true, Tipe: tt.tujuanTipe},
				},
				owned: []entity.GudangInfo{{ID: asalID}},
				stok:  0, // sengaja 0 agar kasus lolos-tipe berhenti di cek stok, bukan repo.Create (repo nil di test ini)
			}
			s := New(nil, p)
			_, err := s.Create(context.Background(), userID, CreateInput{
				ProdukID: produkID, GudangAsalID: asalID, GudangTujuanID: tujuanID, Jumlah: 1,
			})
			if tt.wantErrSubstr == "" {
				// Diizinkan lolos validasi tipe; harus gagal di pengecekan stok berikutnya, bukan di tipe.
				if err == nil || err.Error() == "mutasi stok hanya diizinkan antar gudang perwakilan" {
					t.Fatalf("seharusnya lolos validasi tipe, dapat error: %v", err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErrSubstr {
				t.Fatalf("Create() error = %v, want %q", err, tt.wantErrSubstr)
			}
		})
	}
}
