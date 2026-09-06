package repository

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"statistik-service/internal/client"
	"statistik-service/internal/service"
)

type statistikRepository struct{ cl *client.Client }

// NewStatistikRepository — implementasi berbasis HTTP client ke gudang/produk/
// stok/order/mutasi-stok-service, MENGGANTIKAN raw SQL JOIN lintas-database
// yang sebelumnya langsung baca tabel milik service lain. Semua agregasi
// (SUM/GROUP BY per tanggal/produk/gudang) dilakukan di Go, bukan SQL.
//
// CATATAN MIGRASI: dua query lama (Pemasukan & Activity Logs) memakai kolom
// "created_by_id"/"tipe_mutasi" dan tabel "mutasi_stok_items" yang TIDAK ADA
// di skema mutasi_stoks yang sebenarnya (sisa referensi skema monolith lama)
// — di bawah ini disesuaikan dengan skema aktual (user_id, status, jumlah
// langsung di mutasi_stoks, tanpa tabel items terpisah).
func NewStatistikRepository(cl *client.Client) service.StatistikRepository {
	return &statistikRepository{cl: cl}
}

func (r *statistikRepository) GetGudangIDsByUserID(userID string) ([]string, error) {
	return r.cl.GudangIDsByUserID(context.Background(), userID)
}

func sumMasuk(rows []client.StokMasukRow) int {
	total := 0
	for _, x := range rows {
		total += x.JmlDariPabrik + x.JmlDariMutasi + x.ReturKonsumen
	}
	return total
}

func sumKeluar(rows []client.StokKeluarRow) int {
	total := 0
	for _, x := range rows {
		total += x.JmlPenjualan + x.JmlMutasiKeluar + x.CSR + x.Promo + x.Rusak + x.ReturKePabrik
	}
	return total
}

func dateOnly(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func formatRupiah(n float64) string {
	return strconv.FormatFloat(n, 'f', 0, 64)
}

func (r *statistikRepository) GetStatistikHarian(gudangIDs []string, tanggal string) (*service.StatistikHarian, error) {
	ctx := context.Background()
	res := &service.StatistikHarian{}

	masukHari, _ := r.cl.StokMasukRange(ctx, gudangIDs, tanggal, tanggal)
	keluarHari, _ := r.cl.StokKeluarRange(ctx, gudangIDs, tanggal, tanggal)
	orderItems, _ := r.cl.OrderItemsRange(ctx, gudangIDs, tanggal, tanggal, []string{"SELESAI"})
	orderKirim, _ := r.cl.OrderItemsRange(ctx, gudangIDs, tanggal, tanggal, []string{"DIKIRIM", "SELESAI"})

	produkMasuk := sumMasuk(masukHari)
	produkKeluar := sumKeluar(keluarHari)

	var estimasiPenjualan float64
	for _, it := range orderItems {
		estimasiPenjualan += it.TotalHarga
	}
	distinctOrders := map[string]bool{}
	for _, it := range orderKirim {
		distinctOrders[it.OrderID] = true
	}

	res.KpiCards = []service.KpiCard{
		{Title: "Produk Keluar", Value: strconv.Itoa(produkKeluar), Unit: "Dus", Icon: "package"},
		{Title: "Produk Masuk", Value: strconv.Itoa(produkMasuk), Unit: "Dus", Icon: "arrow-down-circle"},
		{Title: "Estimasi Penjualan", Value: formatRupiah(estimasiPenjualan), Unit: "", Icon: "credit-card"},
		{Title: "Jumlah Pengiriman", Value: strconv.Itoa(len(distinctOrders)), Unit: "", Icon: "truck"},
	}

	// ── Daily out chart 7 hari ──────────────────────────────────────────────
	end, err := time.Parse("2006-01-02", tanggal)
	if err == nil {
		start := end.AddDate(0, 0, -6)
		keluar7, _ := r.cl.StokKeluarRange(ctx, gudangIDs, start.Format("2006-01-02"), tanggal)
		byDate := map[string]int{}
		for _, x := range keluar7 {
			d := dateOnly(x.Tanggal)
			byDate[d] += x.JmlPenjualan + x.JmlMutasiKeluar + x.CSR + x.Promo + x.Rusak + x.ReturKePabrik
		}
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			ds := d.Format("2006-01-02")
			res.DailyOutChart = append(res.DailyOutChart, service.DailyOutChart{Tanggal: ds, Jumlah: byDate[ds]})
		}
	}

	// ── Kumpulkan produk_id yang relevan untuk hydrate nama/kategori/kemasan ──
	produkIDSet := map[string]bool{}
	for _, x := range masukHari {
		produkIDSet[x.ProdukID] = true
	}
	for _, x := range keluarHari {
		produkIDSet[x.ProdukID] = true
	}
	produkIDs := make([]string, 0, len(produkIDSet))
	for id := range produkIDSet {
		produkIDs = append(produkIDs, id)
	}
	produkMap, _ := r.cl.ProdukByIDs(ctx, produkIDs)

	// ── Packaging distribution ────────────────────────────────────────────────
	type pkgAgg struct {
		label string
		value int
	}
	pkgTotals := map[string]*pkgAgg{}
	for _, x := range keluarHari {
		p := produkMap[x.ProdukID]
		key := p.Nama + " - " + p.Kategori + " - " + p.Kemasan
		if pkgTotals[key] == nil {
			pkgTotals[key] = &pkgAgg{label: key}
		}
		pkgTotals[key].value += x.JmlPenjualan + x.JmlMutasiKeluar
	}
	for _, v := range pkgTotals {
		res.PackagingDistribution = append(res.PackagingDistribution, service.PackagingDistribution{Label: v.label, Value: v.value})
	}
	sort.Slice(res.PackagingDistribution, func(i, j int) bool {
		return res.PackagingDistribution[i].Value > res.PackagingDistribution[j].Value
	})

	// ── Rekap data (gabungan masuk + keluar per produk) ──────────────────────
	type rekapAgg struct {
		kemasan       string
		masuk, keluar int
	}
	rekapByProduk := map[string]*rekapAgg{}
	for _, x := range masukHari {
		p := produkMap[x.ProdukID]
		if rekapByProduk[x.ProdukID] == nil {
			rekapByProduk[x.ProdukID] = &rekapAgg{kemasan: p.Kemasan}
		}
		rekapByProduk[x.ProdukID].masuk += x.JmlDariPabrik + x.JmlDariMutasi + x.ReturKonsumen
	}
	for _, x := range keluarHari {
		p := produkMap[x.ProdukID]
		if rekapByProduk[x.ProdukID] == nil {
			rekapByProduk[x.ProdukID] = &rekapAgg{kemasan: p.Kemasan}
		}
		rekapByProduk[x.ProdukID].keluar += x.JmlPenjualan + x.JmlMutasiKeluar + x.CSR + x.Promo + x.Rusak + x.ReturKePabrik
	}
	sisaByProduk := map[string]int{}
	for _, x := range masukHari {
		sisaByProduk[x.ProdukID] += x.StokAkhirBaik
	}
	for pid, agg := range rekapByProduk {
		res.RekapData = append(res.RekapData, service.RekapData{
			Tanggal: tanggal, Kemasan: agg.kemasan,
			Masuk: agg.masuk, Keluar: agg.keluar, Sisa: sisaByProduk[pid],
		})
	}

	// ── Activity logs — 5 mutasi terbaru untuk gudang ini (tanpa filter tanggal,
	// sama seperti perilaku SQL asli yang tidak membatasi tanggal) ───────────
	wideStart := end.AddDate(-1, 0, 0).Format("2006-01-02")
	mutasiAll, _ := r.cl.MutasiRange(ctx, gudangIDs, wideStart, tanggal)
	for i, m := range mutasiAll {
		if i >= 5 {
			break
		}
		res.ActivityLogs = append(res.ActivityLogs, service.ActivityLog{
			PIC: m.UserID, Activity: "Mutasi Stok", Status: m.Status,
		})
	}

	// ── Pemasukan (dari mutasi masuk ke gudang ini, per hari-dalam-bulan) ────
	gudangNames, _ := r.cl.GudangNames(ctx)
	mutasiMasuk, _ := r.cl.MutasiRange(ctx, gudangIDs, tanggal, tanggal)
	pemasukanByDay := map[int]*service.PemasukanData{}
	for _, m := range mutasiMasuk {
		isTujuan := false
		for _, gid := range gudangIDs {
			if gid == m.GudangTujuanID {
				isTujuan = true
				break
			}
		}
		if !isTujuan {
			continue
		}
		t, err := time.Parse(time.RFC3339, m.Tanggal)
		if err != nil {
			t, _ = time.Parse("2006-01-02", dateOnly(m.Tanggal))
		}
		day := t.Day()
		if pemasukanByDay[day] == nil {
			pemasukanByDay[day] = &service.PemasukanData{Tanggal: day}
		}
		pemasukanByDay[day].DariMutasi += m.Jumlah
		pemasukanByDay[day].Jumlah += m.Jumlah
		asalNama := gudangNames[m.GudangAsalID]
		if asalNama != "" {
			pemasukanByDay[day].NamaGudang = "Dari " + asalNama
		}
	}
	for _, v := range pemasukanByDay {
		res.Pemasukan = append(res.Pemasukan, *v)
	}
	sort.Slice(res.Pemasukan, func(i, j int) bool { return res.Pemasukan[i].Tanggal < res.Pemasukan[j].Tanggal })

	// ── Pengeluaran (stok keluar + mutasi keluar dari gudang ini, per hari) ──
	pengeluaranByDay := map[int]*service.PengeluaranData{}
	for _, x := range keluarHari {
		t, err := time.Parse(time.RFC3339, x.Tanggal)
		if err != nil {
			t, _ = time.Parse("2006-01-02", dateOnly(x.Tanggal))
		}
		day := t.Day()
		if pengeluaranByDay[day] == nil {
			pengeluaranByDay[day] = &service.PengeluaranData{Tanggal: day}
		}
		pengeluaranByDay[day].Penjualan += x.JmlPenjualan
		pengeluaranByDay[day].CSR += x.CSR
		pengeluaranByDay[day].Promo += x.Promo
		pengeluaranByDay[day].Rusak += x.Rusak
		pengeluaranByDay[day].ReturPabrik += x.ReturKePabrik
		pengeluaranByDay[day].Jumlah += x.JmlPenjualan + x.CSR + x.Promo + x.Rusak + x.ReturKePabrik
	}
	for _, m := range mutasiMasuk { // mutasiMasuk juga berisi mutasi keluar dari asal (rentang sama)
		isAsal := false
		for _, gid := range gudangIDs {
			if gid == m.GudangAsalID {
				isAsal = true
				break
			}
		}
		if !isAsal {
			continue
		}
		t, err := time.Parse(time.RFC3339, m.Tanggal)
		if err != nil {
			t, _ = time.Parse("2006-01-02", dateOnly(m.Tanggal))
		}
		day := t.Day()
		if pengeluaranByDay[day] == nil {
			pengeluaranByDay[day] = &service.PengeluaranData{Tanggal: day}
		}
		pengeluaranByDay[day].Mutasi += m.Jumlah
		pengeluaranByDay[day].Jumlah += m.Jumlah
		tujuanNama := gudangNames[m.GudangTujuanID]
		if tujuanNama != "" {
			pengeluaranByDay[day].KeGudang = "Ke " + tujuanNama
		}
	}
	for _, v := range pengeluaranByDay {
		res.Pengeluaran = append(res.Pengeluaran, *v)
	}
	sort.Slice(res.Pengeluaran, func(i, j int) bool { return res.Pengeluaran[i].Tanggal < res.Pengeluaran[j].Tanggal })

	return res, nil
}

func (r *statistikRepository) GetStatistikBulanan(gudangIDs []string, bulan string) (*service.StatistikHarian, error) {
	ctx := context.Background()
	res := &service.StatistikHarian{}

	bulanStart, err := time.Parse("2006-01", bulan)
	if err != nil {
		return nil, fmt.Errorf("format bulan tidak valid, harus YYYY-MM: %w", err)
	}
	bulanEnd := bulanStart.AddDate(0, 1, -1)
	startStr, endStr := bulanStart.Format("2006-01-02"), bulanEnd.Format("2006-01-02")

	masuk, _ := r.cl.StokMasukRange(ctx, gudangIDs, startStr, endStr)
	keluar, _ := r.cl.StokKeluarRange(ctx, gudangIDs, startStr, endStr)
	orderSelesai, _ := r.cl.OrderItemsRange(ctx, gudangIDs, startStr, endStr, []string{"SELESAI"})
	orderKirim, _ := r.cl.OrderItemsRange(ctx, gudangIDs, startStr, endStr, []string{"DIKIRIM", "SELESAI"})

	produkMasuk := sumMasuk(masuk)
	produkKeluar := sumKeluar(keluar)
	var estimasiPenjualan float64
	for _, it := range orderSelesai {
		estimasiPenjualan += it.TotalHarga
	}
	distinctOrders := map[string]bool{}
	for _, it := range orderKirim {
		distinctOrders[it.OrderID] = true
	}

	res.KpiCards = []service.KpiCard{
		{Title: "Produk Keluar", Value: strconv.Itoa(produkKeluar), Unit: "Dus", Icon: "package"},
		{Title: "Produk Masuk", Value: strconv.Itoa(produkMasuk), Unit: "Dus", Icon: "arrow-down-circle"},
		{Title: "Estimasi Penjualan", Value: "Rp" + formatRupiah(estimasiPenjualan), Unit: "", Icon: "credit-card"},
		{Title: "Jumlah Pengiriman", Value: strconv.Itoa(len(distinctOrders)), Unit: "", Icon: "truck"},
	}

	byDate := map[string]int{}
	for _, x := range keluar {
		d := dateOnly(x.Tanggal)
		byDate[d] += x.JmlPenjualan + x.JmlMutasiKeluar + x.CSR + x.Promo + x.Rusak + x.ReturKePabrik
	}
	for d := bulanStart; !d.After(bulanEnd); d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		res.DailyOutChart = append(res.DailyOutChart, service.DailyOutChart{Tanggal: ds, Jumlah: byDate[ds]})
	}

	return res, nil
}

func (r *statistikRepository) GetLowStockAlert(gudangIDs []string, minStok int) ([]service.LowStockAlert, error) {
	ctx := context.Background()
	latest, err := r.cl.StokMasukLatest(ctx, gudangIDs)
	if err != nil {
		return nil, err
	}

	gudangNames, _ := r.cl.GudangNames(ctx)
	produkIDSet := map[string]bool{}
	for _, x := range latest {
		produkIDSet[x.ProdukID] = true
	}
	produkIDs := make([]string, 0, len(produkIDSet))
	for id := range produkIDSet {
		produkIDs = append(produkIDs, id)
	}
	produkMap, _ := r.cl.ProdukByIDs(ctx, produkIDs)

	var alerts []service.LowStockAlert
	for _, x := range latest {
		if x.StokAkhirBaik > minStok {
			continue
		}
		namaGudang := gudangNames[x.GudangID]
		namaProduk := produkMap[x.ProdukID].Nama
		status, message := "RENDAH", fmt.Sprintf("Stok %s di %s tersisa %d unit", namaProduk, namaGudang, x.StokAkhirBaik)
		if x.StokAkhirBaik == 0 {
			status = "HABIS"
			message = fmt.Sprintf("Stok %s di %s sudah habis!", namaProduk, namaGudang)
		} else if x.StokAkhirBaik <= minStok {
			status = "KRITIS"
		}
		alerts = append(alerts, service.LowStockAlert{
			NamaGudang: namaGudang, NamaProduk: namaProduk,
			StokSaat: x.StokAkhirBaik, MinStok: minStok,
			Status: status, Message: message,
		})
	}
	sort.Slice(alerts, func(i, j int) bool { return alerts[i].StokSaat < alerts[j].StokSaat })
	return alerts, nil
}
