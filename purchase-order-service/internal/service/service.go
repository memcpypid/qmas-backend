package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"purchase-order-service/internal/entity"
	"purchase-order-service/internal/port"
	"purchase-order-service/internal/repository"

	"github.com/google/uuid"
)

type ItemInput struct {
	ProdukID    string  `json:"produk_id" binding:"required,uuid"`
	Jumlah      int     `json:"jumlah" binding:"required,gt=0"`
	HargaSatuan float64 `json:"harga_satuan"`
	Diskon      int     `json:"diskon" binding:"gte=0,lte=100"`
}
type CreateInput struct {
	NomorPO, NomorFaktur, GudangPemasokID, Catatan, TanggalJatuhTempo string
	Items                                                             []ItemInput
}
type ProcessItemInput struct {
	ID     string `json:"id" binding:"required,uuid"`
	Diskon *int   `json:"diskon" binding:"omitempty,gte=0,lte=100"`
}
type ProcessInput struct {
	MOU, TanggalJatuhTempo, Catatan, Keterangan string
	Items                                       []ProcessItemInput
}
type Service struct {
	repo   *repository.Repository
	gudang port.GudangClient
	produk port.ProdukClient
	stok   port.StokClient
}

func New(repo *repository.Repository, g port.GudangClient, p port.ProdukClient, s port.StokClient) *Service {
	return &Service{repo: repo, gudang: g, produk: p, stok: s}
}

func tipePO(peminta, pemasok string) (string, error) {
	p := strings.ToUpper(peminta)
	s := strings.ToUpper(pemasok)
	switch {
	case p == "PERWAKILAN" && s == "MARKETING":
		return "MARKETING_TO_PERWAKILAN", nil
	case p == "MARKETING" && s == "PABRIK":
		return "PABRIK_TO_MARKETING", nil
	case p == "MARKETING" && s == "MARKETING":
		return "MARKETING_TO_MARKETING", nil
	case p == "PABRIK" && s == "PABRIK":
		return "PABRIK_TO_PABRIK", nil
	default:
		return "", fmt.Errorf("arah PO %s ke %s tidak diizinkan", s, p)
	}
}
func (s *Service) Create(ctx context.Context, userID, role string, in CreateInput) (*entity.PurchaseOrder, error) {
	actor, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("user tidak valid")
	}
	peminta, err := s.gudang.ByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("gudang peminta: %w", err)
	}
	pemasok, err := s.gudang.ByID(ctx, in.GudangPemasokID)
	if err != nil {
		return nil, fmt.Errorf("gudang pemasok: %w", err)
	}
	if !peminta.Aktif || !pemasok.Aktif {
		return nil, errors.New("gudang tidak aktif")
	}
	if peminta.ID == pemasok.ID {
		return nil, errors.New("gudang peminta dan pemasok tidak boleh sama")
	}
	tipe, err := tipePO(peminta.Tipe, pemasok.Tipe)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(in.Items))
	seen := map[string]bool{}
	for _, it := range in.Items {
		if seen[it.ProdukID] {
			return nil, fmt.Errorf("produk duplikat: %s", it.ProdukID)
		}
		seen[it.ProdukID] = true
		ids = append(ids, it.ProdukID)
	}
	products, err := s.produk.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(products) != len(ids) {
		return nil, errors.New("sebagian produk tidak ditemukan")
	}
	categoryPrices := map[string]float64{}
	if strings.ToLower(role) == "admin_gudang" {
		categoryPrices, err = s.produk.PricesByCategory(ctx, "GUDANG", ids)
		if err != nil {
			return nil, err
		}
		if len(categoryPrices) != len(ids) {
			return nil, errors.New("harga kategori GUDANG belum lengkap")
		}
	}
	role = strings.ToLower(role)
	if role != "admin_marketing" && role != "admin_gudang" && role != "admin_pabrik" {
		return nil, errors.New("role tidak diizinkan membuat PO")
	}
	po := &entity.PurchaseOrder{ID: uuid.New(), NomorPO: in.NomorPO, NomorFaktur: in.NomorFaktur, GudangPemintaID: uuid.MustParse(peminta.ID), GudangPemasokID: uuid.MustParse(pemasok.ID), TipePO: tipe, CreatedByID: actor, Status: entity.StatusDraft, Catatan: in.Catatan, MOU: "BELUM BAYAR"}
	if in.TanggalJatuhTempo != "" {
		v, e := time.Parse("2006-01-02", in.TanggalJatuhTempo)
		if e != nil {
			return nil, errors.New("tanggal jatuh tempo harus YYYY-MM-DD")
		}
		po.TanggalJatuhTempo = &v
	}
	for _, it := range in.Items {
		harga := it.HargaSatuan
		if harga == 0 {
			harga = products[it.ProdukID].Harga
			if v, ok := categoryPrices[it.ProdukID]; ok {
				harga = v
			}
		}
		total := harga * float64(it.Jumlah) * (100 - float64(it.Diskon)) / 100
		po.Items = append(po.Items, entity.PurchaseOrderItem{ID: uuid.New(), PurchaseOrderID: po.ID, ProdukID: uuid.MustParse(it.ProdukID), Jumlah: it.Jumlah, HargaSatuan: harga, Diskon: it.Diskon, TotalHarga: total})
	}
	if err := s.repo.Create(po, actor); err != nil {
		return nil, err
	}
	created, err := s.repo.ByID(po.ID.String())
	if err != nil {
		return nil, err
	}
	return s.hydrate(ctx, created)
}
func (s *Service) ByID(ctx context.Context, id, userID string) (*entity.PurchaseOrder, error) {
	po, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	g, err := s.gudang.ByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if g.ID != po.GudangPemintaID.String() && g.ID != po.GudangPemasokID.String() {
		return nil, errors.New("PO bukan milik gudang pengguna")
	}
	return s.hydrate(ctx, po)
}
func (s *Service) List(ctx context.Context, userID, role string, limit, offset int) ([]entity.PurchaseOrder, int64, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	var ids []string
	if strings.ToLower(role) != "admin_pusat" {
		gs, err := s.gudang.ByUserIDs(ctx, userID)
		if err != nil {
			return nil, 0, err
		}
		for _, g := range gs {
			ids = append(ids, g.ID)
		}
		if len(ids) == 0 {
			return []entity.PurchaseOrder{}, 0, nil
		}
	}
	list, total, err := s.repo.ListMany(ids, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	for i := range list {
		if _, err = s.hydrate(ctx, &list[i]); err != nil {
			return nil, 0, err
		}
	}
	return list, total, nil
}

func (s *Service) hydrate(ctx context.Context, po *entity.PurchaseOrder) (*entity.PurchaseOrder, error) {
	asal, err := s.gudang.ByID(ctx, po.GudangPemintaID.String())
	if err != nil {
		return nil, err
	}
	tujuan, err := s.gudang.ByID(ctx, po.GudangPemasokID.String())
	if err != nil {
		return nil, err
	}
	po.GudangAsal = &entity.GudangInfo{ID: asal.ID, Nama: asal.Nama, Tipe: asal.Tipe, Aktif: asal.Aktif}
	po.GudangTujuan = &entity.GudangInfo{ID: tujuan.ID, Nama: tujuan.Nama, Tipe: tujuan.Tipe, Aktif: tujuan.Aktif}
	ids := make([]string, 0, len(po.Items))
	for _, it := range po.Items {
		ids = append(ids, it.ProdukID.String())
	}
	products, err := s.produk.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range po.Items {
		p := products[po.Items[i].ProdukID.String()]
		po.Items[i].Produk = &entity.ProdukInfo{ID: p.ID, Nama: p.Nama, Harga: p.Harga}
	}
	return po, nil
}

func (s *Service) Update(ctx context.Context, id, user string, in CreateInput) (*entity.PurchaseOrder, error) {
	po, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	g, err := s.gudang.ByUserID(ctx, user)
	if err != nil {
		return nil, err
	}
	if g.ID != po.GudangPemintaID.String() {
		return nil, errors.New("hanya gudang peminta dapat mengubah PO")
	}
	if po.Status != entity.StatusDraft && po.Status != entity.StatusDiajukan {
		return nil, errors.New("PO yang sudah diproses tidak dapat diubah")
	}
	po.NomorPO, po.NomorFaktur, po.Catatan = in.NomorPO, in.NomorFaktur, in.Catatan
	var items []entity.PurchaseOrderItem
	if in.Items != nil {
		ids := make([]string, 0, len(in.Items))
		for _, it := range in.Items {
			ids = append(ids, it.ProdukID)
		}
		products, e := s.produk.ByIDs(ctx, ids)
		if e != nil {
			return nil, e
		}
		for _, it := range in.Items {
			harga := it.HargaSatuan
			if harga == 0 {
				harga = products[it.ProdukID].Harga
			}
			items = append(items, entity.PurchaseOrderItem{ID: uuid.New(), PurchaseOrderID: po.ID, ProdukID: uuid.MustParse(it.ProdukID), Jumlah: it.Jumlah, HargaSatuan: harga, Diskon: it.Diskon, TotalHarga: harga * float64(it.Jumlah) * (100 - float64(it.Diskon)) / 100})
		}
	}
	if err = s.repo.Update(po, items); err != nil {
		return nil, err
	}
	return s.ByID(ctx, id, user)
}
func (s *Service) transition(ctx context.Context, id, userID string, from, to entity.Status, note string, checkStock bool) (*entity.PurchaseOrder, error) {
	po, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != from {
		return nil, fmt.Errorf("status harus %s, saat ini %s", from, po.Status)
	}
	actor, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}
	actorGudang, err := s.gudang.ByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if (to == entity.StatusDiajukan || to == entity.StatusDiterima) && actorGudang.ID != po.GudangPemintaID.String() {
		return nil, errors.New("aksi hanya untuk gudang peminta")
	}
	if (to == entity.StatusDisetujui || to == entity.StatusDitolak || to == entity.StatusDisiapkan || to == entity.StatusDikirim) && actorGudang.ID != po.GudangPemasokID.String() {
		return nil, errors.New("aksi hanya untuk gudang pemasok")
	}
	if checkStock {
		for _, it := range po.Items {
			available, e := s.stok.Available(ctx, po.GudangPemasokID.String(), it.ProdukID.String())
			if e != nil {
				return nil, e
			}
			if available < it.Jumlah {
				return nil, fmt.Errorf("stok produk %s tidak cukup: %d/%d", it.ProdukID, available, it.Jumlah)
			}
		}
	}
	if err := s.repo.Transition(po.ID, from, to, actor, note); err != nil {
		return nil, err
	}
	updated, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	return s.hydrate(ctx, updated)
}
func (s *Service) Ajukan(ctx context.Context, id, user string) (*entity.PurchaseOrder, error) {
	return s.transition(ctx, id, user, entity.StatusDraft, entity.StatusDiajukan, "PO diajukan", false)
}
func (s *Service) Setujui(ctx context.Context, id, user string) (*entity.PurchaseOrder, error) {
	return s.transition(ctx, id, user, entity.StatusDiajukan, entity.StatusDisetujui, "PO disetujui", true)
}
func (s *Service) Tolak(ctx context.Context, id, user, note string) (*entity.PurchaseOrder, error) {
	return s.transition(ctx, id, user, entity.StatusDiajukan, entity.StatusDitolak, note, false)
}
func (s *Service) Siapkan(ctx context.Context, id, user string) (*entity.PurchaseOrder, error) {
	return s.transition(ctx, id, user, entity.StatusDisetujui, entity.StatusDisiapkan, "Barang dipersiapkan", false)
}
func (s *Service) Proses(ctx context.Context, id, user string, in ProcessInput) (*entity.PurchaseOrder, error) {
	po, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != entity.StatusDiajukan {
		return nil, fmt.Errorf("status harus %s, saat ini %s", entity.StatusDiajukan, po.Status)
	}
	actor, err := uuid.Parse(user)
	if err != nil {
		return nil, errors.New("user tidak valid")
	}
	g, err := s.gudang.ByUserID(ctx, user)
	if err != nil {
		return nil, err
	}
	if g.ID != po.GudangPemasokID.String() {
		return nil, errors.New("aksi hanya untuk gudang pemasok")
	}
	for _, it := range po.Items {
		available, e := s.stok.Available(ctx, po.GudangPemasokID.String(), it.ProdukID.String())
		if e != nil {
			return nil, e
		}
		if available < it.Jumlah {
			return nil, fmt.Errorf("stok produk %s tidak cukup: %d/%d", it.ProdukID, available, it.Jumlah)
		}
	}
	po.MOU, po.Catatan, po.Keterangan = in.MOU, in.Catatan, in.Keterangan
	if po.MOU == "" {
		po.MOU = "BELUM BAYAR"
	}
	if in.TanggalJatuhTempo != "" {
		v, e := time.Parse("2006-01-02", in.TanggalJatuhTempo)
		if e != nil {
			return nil, errors.New("tanggal jatuh tempo harus YYYY-MM-DD")
		}
		po.TanggalJatuhTempo = &v
	}
	byID := map[string]*int{}
	for _, it := range in.Items {
		byID[it.ID] = it.Diskon
	}
	for i := range po.Items {
		if d, ok := byID[po.Items[i].ID.String()]; ok && d != nil {
			po.Items[i].Diskon = *d
			po.Items[i].TotalHarga = po.Items[i].HargaSatuan * float64(po.Items[i].Jumlah) * (100 - float64(*d)) / 100
		}
	}
	if err = s.repo.UpdateProcess(po, actor, po.Items); err != nil {
		return nil, err
	}
	updated, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	return s.hydrate(ctx, updated)
}
func (s *Service) Kirim(ctx context.Context, id, user string) (*entity.PurchaseOrder, error) {
	return s.transition(ctx, id, user, entity.StatusDisiapkan, entity.StatusDikirim, "Barang dikirim", true)
}
func (s *Service) Terima(ctx context.Context, id, user string) (*entity.PurchaseOrder, error) {
	po, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	if po.Status != entity.StatusDikirim {
		return nil, errors.New("PO harus berstatus DIKIRIM")
	}
	g, err := s.gudang.ByUserID(ctx, user)
	if err != nil {
		return nil, err
	}
	if g.ID != po.GudangPemintaID.String() {
		return nil, errors.New("hanya gudang peminta dapat menerima")
	}
	items := make([]port.TransferItem, 0, len(po.Items))
	for _, it := range po.Items {
		items = append(items, port.TransferItem{ProdukID: it.ProdukID.String(), Jumlah: it.Jumlah})
	}
	if err := s.stok.Transfer(ctx, po.GudangPemasokID.String(), po.GudangPemintaID.String(), items, "po:"+po.ID.String()+":terima"); err != nil {
		return nil, err
	}
	_, err = s.transition(ctx, id, user, entity.StatusDikirim, entity.StatusDiterima, "Barang diterima", false)
	if err != nil {
		return nil, err
	}
	return s.transition(ctx, id, user, entity.StatusDiterima, entity.StatusSelesai, "PO selesai", false)
}

func (s *Service) UpdateHarga(ctx context.Context, id, user string, items []entity.PurchaseOrderItem) (*entity.PurchaseOrder, error) {
	po, err := s.repo.ByID(id)
	if err != nil {
		return nil, err
	}
	g, err := s.gudang.ByUserID(ctx, user)
	if err != nil {
		return nil, err
	}
	if g.ID != po.GudangPemasokID.String() {
		return nil, errors.New("hanya gudang pemasok dapat mengubah harga")
	}
	for i := range items {
		items[i].TotalHarga = items[i].HargaSatuan * float64(items[i].Jumlah) * (100 - float64(items[i].Diskon)) / 100
	}
	if err = s.repo.UpdatePrices(po.ID, items); err != nil {
		return nil, err
	}
	return s.ByID(ctx, id, user)
}

// --- SuratJalan ---

type SuratJalanItemInput struct {
	ProdukID   string `json:"produk_id" binding:"required,uuid"`
	Jumlah     int    `json:"jumlah" binding:"required,gt=0"`
	Satuan     string `json:"satuan"`
	Keterangan string `json:"keterangan"`
}

type SuratJalanInput struct {
	NomorSurat       string                `json:"nomor_surat" binding:"required"`
	Tanggal          string                `json:"tanggal" binding:"required"`
	POID             string                `json:"po_id" binding:"required,uuid"`
	Customer         string                `json:"customer" binding:"required"`
	Alamat           string                `json:"alamat"`
	Telepon          string                `json:"telepon"`
	Keuangan         *string               `json:"keuangan"`
	Logistik         *string               `json:"logistik"`
	Driver           *string               `json:"driver"`
	CustomerPenerima *string               `json:"customer_penerima"`
	Items            []SuratJalanItemInput `json:"items" binding:"required,min=1,dive"`
}

func (s *Service) SuratJalanGetAll(limit, offset int) ([]entity.SuratJalan, int64, error) {
	return s.repo.SuratJalanGetAll(limit, offset)
}

func (s *Service) SuratJalanByID(id string) (*entity.SuratJalan, error) {
	return s.repo.SuratJalanByID(id)
}

func (s *Service) SuratJalanByPOID(poID string) ([]entity.SuratJalan, error) {
	return s.repo.SuratJalanByPOID(poID)
}

func (s *Service) SuratJalanByUser(userID string) ([]entity.SuratJalan, error) {
	return s.repo.SuratJalanByUser(userID)
}

func (s *Service) SuratJalanCreate(userID string, in SuratJalanInput) (*entity.SuratJalan, error) {
	po, err := s.repo.ByID(in.POID)
	if err != nil {
		return nil, errors.New("purchase order tidak ditemukan")
	}
	if po.Status != entity.StatusDikirim && po.Status != entity.StatusDiterima && po.Status != entity.StatusSelesai {
		return nil, errors.New("surat jalan hanya bisa dibuat untuk PO berstatus DIKIRIM, DITERIMA, atau SELESAI")
	}
	tanggal, err := time.Parse("2006-01-02", in.Tanggal)
	if err != nil {
		tanggal = time.Now()
	}
	poID, _ := uuid.Parse(in.POID)
	dibuatOlehID, _ := uuid.Parse(userID)
	sj := &entity.SuratJalan{
		ID: uuid.New(), NomorSurat: in.NomorSurat, Tanggal: tanggal,
		POID: poID, Customer: in.Customer, Alamat: in.Alamat, Telepon: in.Telepon,
		DibuatOlehID: dibuatOlehID, Keuangan: in.Keuangan, Logistik: in.Logistik,
		Driver: in.Driver, CustomerPenerima: in.CustomerPenerima,
	}
	for _, it := range in.Items {
		produkID, _ := uuid.Parse(it.ProdukID)
		sj.Items = append(sj.Items, entity.SuratJalanItem{
			ID: uuid.New(), SuratJalanID: sj.ID,
			ProdukID: produkID, Jumlah: it.Jumlah, Satuan: it.Satuan, Keterangan: it.Keterangan,
		})
	}
	return sj, s.repo.SuratJalanCreate(sj)
}

func (s *Service) SuratJalanUpdate(id, userID string, in SuratJalanInput) (*entity.SuratJalan, error) {
	existing, err := s.repo.SuratJalanByID(id)
	if err != nil {
		return nil, errors.New("surat jalan tidak ditemukan")
	}
	tanggal, err := time.Parse("2006-01-02", in.Tanggal)
	if err != nil {
		tanggal = existing.Tanggal
	}
	existing.NomorSurat = in.NomorSurat
	existing.Tanggal = tanggal
	existing.Customer = in.Customer
	existing.Alamat = in.Alamat
	existing.Telepon = in.Telepon
	existing.Keuangan = in.Keuangan
	existing.Logistik = in.Logistik
	existing.Driver = in.Driver
	existing.CustomerPenerima = in.CustomerPenerima

	var newItems []entity.SuratJalanItem
	for _, it := range in.Items {
		produkID, _ := uuid.Parse(it.ProdukID)
		newItems = append(newItems, entity.SuratJalanItem{
			ID: uuid.New(), SuratJalanID: existing.ID,
			ProdukID: produkID, Jumlah: it.Jumlah, Satuan: it.Satuan, Keterangan: it.Keterangan,
		})
	}
	if err := s.repo.SuratJalanUpdate(id, existing, newItems); err != nil {
		return nil, err
	}
	return s.repo.SuratJalanByID(id)
}

func (s *Service) SuratJalanDelete(id string) error {
	return s.repo.SuratJalanDelete(id)
}
