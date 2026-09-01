package service

import (
	"order-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

// --- Order ---

type OrderRepository interface {
	GetAll(userID string, limit, offset int) ([]entity.Order, int64, error)
	GetByID(id string) (*entity.Order, error)
	GetByNomorFaktur(nomorFaktur string) (*entity.Order, error)
	GetByEcommerceUserID(userID string, limit, offset int) ([]entity.Order, int64, error)
	GetByAdminUserID(userID string, limit, offset int) ([]entity.Order, int64, error)
	CountByEcommerceUserID(userID string) (int64, error)
	Create(order *entity.Order) error
	UpdateStatus(id, status string) error
	IsOwnedByUser(orderID, userID string) (bool, error)
	UpdateOrderItemPrice(itemID string, harga float64) error
	RecalculateTotalHarga(orderID string) error
	Delete(id string) error
	GetAlamat(id string) (*entity.AlamatUser, error)
	GetAlamatByUser(userDataID string) ([]entity.AlamatUser, error)
	CreateAlamat(alamat *entity.AlamatUser) error
	UpdateAlamat(id string, alamat *entity.AlamatUser) error
	DeleteAlamat(id string) error
}

type OrderService interface {
	GetAll(userID string, limit, offset int) ([]entity.Order, int64, error)
	GetByID(id string) (*entity.Order, error)
	GetOrdersByUser(userID string, limit, offset int) ([]entity.Order, int64, error)
	GetOrdersByGudangAdmin(userID string, limit, offset int) ([]entity.Order, int64, error)
	CountOrdersByUser(userID string) (int64, error)
	CreateOrder(input CreateOrderInput) (*entity.Order, error)
	UpdateStatus(id, status string) error
	UpdateStatusByUser(id, status, userID string) error
	UpdateHargaItems(orderID string, items []UpdateHargaItemInput) error
	Delete(id string) error
	GetAlamat(id string) (*entity.AlamatUser, error)
	GetAlamatByUser(userDataID string) ([]entity.AlamatUser, error)
	CreateAlamat(input CreateAlamatInput) (*entity.AlamatUser, error)
	UpdateAlamat(id string, input CreateAlamatInput) error
	DeleteAlamat(id string) error
}

type UpdateHargaItemInput struct {
	ItemID string
	Harga  float64
}

type CreateOrderInput struct {
	DataUserID  uuid.UUID
	AlamatID    uuid.UUID
	NomorFaktur string
	Items       []OrderItemInput
}

type OrderItemInput struct {
	ProdukID uuid.UUID
	GudangID uuid.UUID
	Jumlah   int
}

type CreateAlamatInput struct {
	UserDataID uuid.UUID
	Label      string
	Detail     string
	IsDefault  bool
	DaerahID   uuid.UUID
	WilayahID  uuid.UUID
	Latitude   *float64
	Longitude  *float64
	FotoAlamat *string
}

// --- MetodePembayaran ---

type MetodeRepository interface {
	GetAll() ([]entity.MetodePembayaran, error)
	GetAktif() ([]entity.MetodePembayaran, error)
	GetByID(id string) (*entity.MetodePembayaran, error)
	GetDetailsByMetodeID(metodeID string) ([]entity.DetailMetodePembayaran, error)
	Create(m *entity.MetodePembayaran) error
	Update(id string, m *entity.MetodePembayaran) error
	Delete(id string) error
	CreateDetail(d *entity.DetailMetodePembayaran) error
	UpdateDetail(id string, d *entity.DetailMetodePembayaran) error
	DeleteDetail(id string) error
}

type MetodeService interface {
	GetAll() ([]entity.MetodePembayaran, error)
	GetAktif() ([]entity.MetodePembayaran, error)
	GetByID(id string) (*entity.MetodePembayaran, error)
	ListDetailByMetode(metodeID string) ([]entity.DetailMetodePembayaran, error)
	Create(input CreateMetodeInput) (*entity.MetodePembayaran, error)
	Update(id string, input CreateMetodeInput) error
	Delete(id string) error
	CreateDetail(metodeID string, input CreateDetailMetodeInput) (*entity.DetailMetodePembayaran, error)
	UpdateDetail(id string, input CreateDetailMetodeInput) error
	DeleteDetail(id string) error
}

type CreateMetodeInput struct {
	Nama     string
	Tipe     string
	IsActive bool
}

type CreateDetailMetodeInput struct {
	Label     string
	Value     string
	IsPrimary bool
	Url       string
}

// --- Pembayaran ---

type PembayaranRepository interface {
	GetByOrderID(orderID string) (*entity.Pembayaran, error)
	Create(p *entity.Pembayaran) error
	UpdateStatus(id, status string) error
	AddDetail(d *entity.DetailPembayaran) error
}

type PembayaranService interface {
	GetByOrderID(orderID string) (*entity.Pembayaran, error)
	CreatePembayaran(input CreatePembayaranInput) (*entity.Pembayaran, error)
	BayarCicilan(pembayaranID string, input DetailBayarInput) error
	UpdateStatus(id, status string) error
}

type CreatePembayaranInput struct {
	OrderID          uuid.UUID
	NomorInvoice     string
	Tipe             string
	TotalPembayaran  float64
	JumlahPembayaran float64
	JatuhTempo       *time.Time
}

type DetailBayarInput struct {
	DetailMetodeID uuid.UUID
	JumlahBayar    float64
	BuktiBayar     string
	TanggalBayar   time.Time
}
