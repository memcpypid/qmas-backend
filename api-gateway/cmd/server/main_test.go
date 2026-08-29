package main

import "testing"

func TestIsMutasiStokPath(t *testing.T) {
	tests := map[string]bool{
		"/api/stok/mutasi-stok":       true,
		"/api/stok/mutasi-stok/masuk": true,
		"/api/stok/stok-masuk":        false,
		"/api/stok/mutasi-stok-lama":  false,
	}
	for path, want := range tests {
		if got := isMutasiStokPath(path); got != want {
			t.Errorf("isMutasiStokPath(%q)=%v, want %v", path, got, want)
		}
	}
}
