package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"mutasi-stok-service/internal/client"
	"mutasi-stok-service/internal/entity"
	"mutasi-stok-service/internal/repository"
)

type CreateInput struct {
	ProdukID, GudangAsalID, GudangTujuanID, Tanggal, Keterangan string
	Jumlah                                                      int
}

func (s *Service) CreateBatch(ctx context.Context, user string, inputs []CreateInput) ([]entity.MutasiStok, error) {
	created := make([]entity.MutasiStok, 0, len(inputs))
	for _, input := range inputs {
		m, err := s.Create(ctx, user, input)
		if err != nil {
			var rollbackErr error
			for i := len(created) - 1; i >= 0; i-- {
				moved := created[i]
				if e := s.clients.Transact(ctx, moved.GudangAsalID.String(), moved.ProdukID.String(), "MUTASI_BATAL", moved.Jumlah, "mutasi:"+moved.ID.String()+":batch-rollback"); e != nil {
					rollbackErr = e
					continue
				}
				if e := s.repo.Delete(moved.ID); e != nil {
					rollbackErr = e
				}
			}
			if rollbackErr != nil {
				return nil, fmt.Errorf("%w; rollback batch tidak lengkap: %v", err, rollbackErr)
			}
			return nil, err
		}
		created = append(created, *m)
	}
	return created, nil
}

type Service struct {
	repo    *repository.Repository
	clients client.Provider
}

func New(r *repository.Repository, c client.Provider) *Service { return &Service{repo: r, clients: c} }
func contains(gs []entity.GudangInfo, id string) bool {
	for _, g := range gs {
		if g.ID == id {
			return true
		}
	}
	return false
}
func (s *Service) Create(ctx context.Context, user string, in CreateInput) (*entity.MutasiStok, error) {
	actor, err := uuid.Parse(user)
	if err != nil {
		return nil, errors.New("user tidak valid")
	}
	if in.GudangAsalID == in.GudangTujuanID {
		return nil, errors.New("gudang asal dan tujuan tidak boleh sama")
	}
	asal, err := s.clients.GudangByID(ctx, in.GudangAsalID)
	if err != nil {
		return nil, errors.New("gudang asal tidak ditemukan")
	}
	tujuan, err := s.clients.GudangByID(ctx, in.GudangTujuanID)
	if err != nil {
		return nil, errors.New("gudang tujuan tidak ditemukan")
	}
	if !asal.Aktif || !tujuan.Aktif {
		return nil, errors.New("gudang tidak aktif")
	}
	if asal.Tipe != "PERWAKILAN" || tujuan.Tipe != "PERWAKILAN" {
		return nil, errors.New("mutasi stok hanya diizinkan antar gudang perwakilan")
	}
	owned, err := s.clients.GudangByUser(ctx, user)
	if err != nil || !contains(owned, asal.ID) {
		return nil, errors.New("user bukan pengelola gudang asal")
	}
	if _, err = s.clients.ProdukByID(ctx, in.ProdukID); err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}
	available, err := s.clients.Available(ctx, asal.ID, in.ProdukID)
	if err != nil {
		return nil, err
	}
	if available < in.Jumlah {
		return nil, fmt.Errorf("stok gudang asal tidak mencukupi: %d/%d", available, in.Jumlah)
	}
	tanggal := time.Now()
	if in.Tanggal != "" {
		tanggal, err = time.Parse("2006-01-02", in.Tanggal)
		if err != nil {
			return nil, errors.New("tanggal harus YYYY-MM-DD")
		}
	}
	m := &entity.MutasiStok{ID: uuid.New(), Tanggal: tanggal, UserID: actor, ProdukID: uuid.MustParse(in.ProdukID), GudangAsalID: uuid.MustParse(asal.ID), GudangTujuanID: uuid.MustParse(tujuan.ID), StokAsalMasukHarianID: uuid.Nil, StokAsalKeluarHarianID: uuid.Nil, Jumlah: in.Jumlah, Status: entity.StatusPending, Keterangan: in.Keterangan}
	if err = s.repo.Create(m); err != nil {
		return nil, err
	}
	if err = s.clients.Transact(ctx, asal.ID, in.ProdukID, "MUTASI_KELUAR", in.Jumlah, "mutasi:"+m.ID.String()+":reserve"); err != nil {
		_ = s.repo.Delete(m.ID)
		return nil, err
	}
	return m, nil
}
func (s *Service) authorize(ctx context.Context, user, gudang string) error {
	gs, err := s.clients.GudangByUser(ctx, user)
	if err != nil {
		return err
	}
	if !contains(gs, gudang) {
		return errors.New("aksi tidak diizinkan untuk gudang pengguna")
	}
	return nil
}
func (s *Service) transition(ctx context.Context, id, user, from, to, side string) (*entity.MutasiStok, error) {
	m, err := s.repo.ByID(id)
	if err != nil {
		return nil, errors.New("mutasi tidak ditemukan")
	}
	gudang := m.GudangAsalID.String()
	if side == "tujuan" {
		gudang = m.GudangTujuanID.String()
	}
	if err = s.authorize(ctx, user, gudang); err != nil {
		return nil, err
	}
	uid, err := uuid.Parse(user)
	if err != nil {
		return nil, errors.New("user tidak valid")
	}
	if err = s.repo.Transition(m.ID, from, to, &uid); err != nil {
		return nil, fmt.Errorf("status harus %s", from)
	}
	return s.repo.ByID(id)
}
func (s *Service) Proses(ctx context.Context, id, user string) (*entity.MutasiStok, error) {
	return s.transition(ctx, id, user, entity.StatusPending, entity.StatusDiproses, "asal")
}
func (s *Service) Kirim(ctx context.Context, id, user string) (*entity.MutasiStok, error) {
	return s.transition(ctx, id, user, entity.StatusDiproses, entity.StatusDikirim, "asal")
}
func (s *Service) Tolak(ctx context.Context, id, user string) (*entity.MutasiStok, error) {
	m, err := s.repo.ByID(id)
	if err != nil {
		return nil, errors.New("mutasi tidak ditemukan")
	}
	if err = s.authorize(ctx, user, m.GudangTujuanID.String()); err != nil {
		return nil, err
	}
	if m.Status != entity.StatusPending {
		return nil, fmt.Errorf("status harus %s", entity.StatusPending)
	}
	if err = s.clients.Transact(ctx, m.GudangAsalID.String(), m.ProdukID.String(), "MUTASI_BATAL", m.Jumlah, "mutasi:"+m.ID.String()+":reject"); err != nil {
		return nil, err
	}
	return s.transition(ctx, id, user, entity.StatusPending, entity.StatusDitolak, "tujuan")
}
func (s *Service) Terima(ctx context.Context, id, user string) (*entity.MutasiStok, error) {
	m, err := s.repo.ByID(id)
	if err != nil {
		return nil, errors.New("mutasi tidak ditemukan")
	}
	if err = s.authorize(ctx, user, m.GudangTujuanID.String()); err != nil {
		return nil, err
	}
	if m.Status != entity.StatusDikirim {
		return nil, fmt.Errorf("status harus %s", entity.StatusDikirim)
	}
	if err = s.clients.Transact(ctx, m.GudangTujuanID.String(), m.ProdukID.String(), "MUTASI_MASUK", m.Jumlah, "mutasi:"+m.ID.String()+":receive"); err != nil {
		return nil, err
	}
	return s.transition(ctx, id, user, entity.StatusDikirim, entity.StatusDiterima, "tujuan")
}
func (s *Service) List(ctx context.Context, user, date string, incoming bool) ([]entity.ListResult, error) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, errors.New("tanggal harus YYYY-MM-DD")
	}
	gs, err := s.clients.GudangByUser(ctx, user)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(gs))
	for _, g := range gs {
		ids = append(ids, g.ID)
	}
	if len(ids) == 0 {
		return []entity.ListResult{}, nil
	}
	list, err := s.repo.List(ids, incoming, date)
	if err != nil {
		return nil, err
	}
	out := make([]entity.ListResult, 0, len(list))
	for _, m := range list {
		opponent := m.GudangTujuanID.String()
		if incoming {
			opponent = m.GudangAsalID.String()
		}
		g, _ := s.clients.GudangByID(ctx, opponent)
		p, _ := s.clients.ProdukByID(ctx, m.ProdukID.String())
		out = append(out, entity.ListResult{Produk: &p, Mutasi: m, GudangLawan: &g})
	}
	return out, nil
}
