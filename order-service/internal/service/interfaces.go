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
	GetByEcommerceUserID(userID string, limit, offset int) ([]entity.Order, int64, error)
	GetByAdminUserID(userID string, limit, offset int) ([]entity.Order, int64, error)
	CountByEcommerceUserID(userID string) (int64, error)
	Create(order *entity.Order) error
	UpdateStatus(id, status string) error
	UpdateOrderItemPrice(itemID string, harga float64) error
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
	Harga    float64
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

// --- Keranjang ---

type KeranjangRepository interface {
	GetByUser(userID, gudangID string) (*entity.Keranjang, error)
	GetItemByID(id string) (*entity.KeranjangItem, error)
	CreateOrGet(userID, gudangID string) (*entity.Keranjang, error)
	AddItem(keranjangID uuid.UUID, item *entity.KeranjangItem) error
	UpdateItem(id string, quantity int, harga, subtotal float64) error
	RemoveItem(id string) error
	ClearKeranjang(keranjangID string) error
	CountItemsByUser(userID string) (int64, error)
}

type KeranjangService interface {
	GetKeranjang(userID, gudangID string) (*entity.Keranjang, error)
	AddItem(userID, gudangID string, input KeranjangItemInput) error
	UpdateItem(id string, quantity int) error
	RemoveItem(id string) error
	ClearKeranjang(userID, gudangID string) error
	GetCountByUser(userID string) (int64, error)
}

type KeranjangItemInput struct {
	ProdukID uuid.UUID
	Quantity int
	Harga    float64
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

// --- PurchaseOrder ---

type PurchaseOrderRepository interface {
	GetAll(limit, offset int) ([]entity.PurchaseOrder, int64, error)
	GetByID(id string) (*entity.PurchaseOrder, error)
	GetByGudangIDs(gudangIDs []string) ([]entity.PurchaseOrder, error)
	Create(po *entity.PurchaseOrder) error
	Update(po *entity.PurchaseOrder) error
	UpdateStatus(id, status string) error
	UpdateStatusAndVerified(id, status, verifiedByID string) error
	UpdateFaktur(id, nomorFaktur string) error
	ReplaceItems(poID string, items []entity.PurchaseOrderItem) error
	UpdateItemHarga(itemID string, hargaSatuan float64, jumlah int, diskon int, totalHarga float64) error
	Delete(id string) error
}

type PurchaseOrderService interface {
	GetAll(limit, offset int) ([]entity.PurchaseOrder, int64, error)
	GetByID(id string) (*entity.PurchaseOrder, error)
	Create(input CreatePOInput) (*entity.PurchaseOrder, error)
	Update(id string, input CreatePOInput) (*entity.PurchaseOrder, error)
	UpdateStatus(id, status string) error
	UpdateFaktur(id, nomorFaktur string) error
	Delete(id string) error
	ListByUser(userID string) ([]entity.PurchaseOrder, error)
	ProsesPO(id, userID string, input ProsesPOInput) (*entity.PurchaseOrder, error)
	TolakPO(id, userID string) (*entity.PurchaseOrder, error)
	KirimPO(id, userID string) (*entity.PurchaseOrder, error)
	TerimaPO(id, userID string) (*entity.PurchaseOrder, error)
	UpdateHargaItemPO(items []UpdateHargaItemPOInput) error
	UpdateItemsPO(id string, input CreatePOInput) (*entity.PurchaseOrder, error)
}

type CreatePOInput struct {
	NomorPO           string
	NomorFaktur       string
	GudangAsalID      string
	GudangTujuanID    string
	CreatedByID       string
	Catatan           string
	MOU               string
	Keterangan        string
	TanggalJatuhTempo *string
	Items             []CreatePOItemInput
}

type CreatePOItemInput struct {
	ProdukID    string
	Jumlah      int
	HargaSatuan float64
	Diskon      *int
}

type ProsesPOInput struct {
	MOU               string
	TanggalJatuhTempo string
	Catatan           string
	Keterangan        string
	Items             []ProsesPOItemInput
}

type ProsesPOItemInput struct {
	ID     string
	Diskon *int
}

type UpdateHargaItemPOInput struct {
	ID          string
	HargaSatuan float64
	Jumlah      int
	Diskon      int
}

// --- SuratJalan ---

type SuratJalanRepository interface {
	GetAll(limit, offset int) ([]entity.SuratJalan, int64, error)
	GetByID(id string) (*entity.SuratJalan, error)
	GetByPOID(poID string) ([]entity.SuratJalan, error)
	GetByUser(userID string) ([]entity.SuratJalan, error)
	Create(sj *entity.SuratJalan) error
	Update(sj *entity.SuratJalan) error
	Delete(id string) error
}

type SuratJalanService interface {
	GetAll(limit, offset int) ([]entity.SuratJalan, int64, error)
	GetByID(id string) (*entity.SuratJalan, error)
	GetByPOID(poID string) ([]entity.SuratJalan, error)
	GetByUser(userID string) ([]entity.SuratJalan, error)
	Create(input CreateSuratJalanInput) (*entity.SuratJalan, error)
	Update(id string, input CreateSuratJalanInput) (*entity.SuratJalan, error)
	Delete(id string) error
}

type CreateSuratJalanInput struct {
	NomorSurat       string
	Tanggal          string
	POID             string
	Customer         string
	Alamat           string
	Telepon          string
	DibuatOlehID     string
	Keuangan         *string
	Logistik         *string
	Driver           *string
	CustomerPenerima *string
	Items            []CreateSuratJalanItemInput
}

type CreateSuratJalanItemInput struct {
	ProdukID   string
	Jumlah     int
	Satuan     string
	Keterangan string
}
