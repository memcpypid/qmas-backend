package service

import (
	"mutasi-stok-service/internal/entity"
	"testing"
)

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
