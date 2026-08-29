package service

import (
	"testing"

	"purchase-order-service/internal/entity"
)

func TestStatusKompatibelMonolith(t *testing.T) {
	if entity.StatusDiajukan != "PENDING" || entity.StatusDisetujui != "DIPROSES" || entity.StatusDikirim != "DIKIRIM" || entity.StatusSelesai != "SELESAI" {
		t.Fatal("status PO tidak kompatibel dengan monolith")
	}
}

func TestTipePO(t *testing.T) {
	tests := []struct {
		name, peminta, pemasok, want string
		wantErr                      bool
	}{
		{"pabrik ke marketing", "MARKETING", "PABRIK", "PABRIK_TO_MARKETING", false},
		{"marketing ke marketing", "marketing", "marketing", "MARKETING_TO_MARKETING", false},
		{"pabrik ke pabrik", "PABRIK", "PABRIK", "PABRIK_TO_PABRIK", false},
		{"marketing tidak meminta ke pabrik", "PABRIK", "MARKETING", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tipePO(tt.peminta, tt.pemasok)
			if (err != nil) != tt.wantErr {
				t.Fatalf("tipePO() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("tipePO() = %q, want %q", got, tt.want)
			}
		})
	}
}
