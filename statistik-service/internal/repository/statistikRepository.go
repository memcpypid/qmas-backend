package repository

import (
	"fmt"
	"statistik-service/internal/service"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type statistikRepository struct{ db *gorm.DB }

func NewStatistikRepository(db *gorm.DB) service.StatistikRepository {
	return &statistikRepository{db: db}
}

func (r *statistikRepository) GetGudangIDsByUserID(userID string) ([]string, error) {
	var ids []string
	err := r.db.Raw("SELECT gudang_id::text FROM gudang_users WHERE user_id = ?", userID).Scan(&ids).Error
	return ids, err
}

// placeholders builds PostgreSQL IN clause for UUID slice
func placeholders(ids []string) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("'%s'", id)
	}
	return strings.Join(parts, ",")
}

func (r *statistikRepository) GetStatistikHarian(gudangIDs []string, tanggal string) (*service.StatistikHarian, error) {
	res := &service.StatistikHarian{}
	ph := placeholders(gudangIDs)

	// KPI: produk masuk
	var produkMasuk, produkKeluar int
	var estimasiPenjualan float64
	var jumlahPengiriman int64

	r.db.Raw(fmt.Sprintf(`
		SELECT COALESCE(SUM(jml_dari_pabrik + jml_dari_mutasi + retur_konsumen), 0)
		FROM stok_masuk_harians
		WHERE gudang_id IN (%s) AND DATE(tanggal) = ?`, ph), tanggal).Scan(&produkMasuk)

	r.db.Raw(fmt.Sprintf(`
		SELECT COALESCE(SUM(jml_penjualan + jml_mutasi_keluar + csr + promo + rusak + retur_ke_pabrik), 0)
		FROM stok_keluar_harians
		WHERE gudang_id IN (%s) AND DATE(tanggal) = ?`, ph), tanggal).Scan(&produkKeluar)

	r.db.Raw(fmt.Sprintf(`
		SELECT COALESCE(SUM(o.total_harga), 0)
		FROM orders o JOIN order_items oi ON o.id = oi.order_id
		WHERE oi.gudang_id IN (%s) AND o.status IN ('PAID','SELESAI') AND DATE(o.created_at) = ?`, ph), tanggal).Scan(&estimasiPenjualan)

	r.db.Raw(fmt.Sprintf(`
		SELECT COUNT(DISTINCT o.id) FROM orders o JOIN order_items oi ON o.id = oi.order_id
		WHERE oi.gudang_id IN (%s) AND o.status IN ('DIKIRIM','SELESAI') AND DATE(o.created_at) = ?`, ph), tanggal).Scan(&jumlahPengiriman)

	res.KpiCards = []service.KpiCard{
		{Title: "Produk Keluar", Value: strconv.Itoa(produkKeluar), Unit: "Dus", Icon: "package"},
		{Title: "Produk Masuk", Value: strconv.Itoa(produkMasuk), Unit: "Dus", Icon: "arrow-down-circle"},
		{Title: "Estimasi Penjualan", Value: formatRupiah(estimasiPenjualan), Unit: "", Icon: "credit-card"},
		{Title: "Jumlah Pengiriman", Value: strconv.FormatInt(jumlahPengiriman, 10), Unit: "", Icon: "truck"},
	}

	// Daily out chart 7 hari
	r.db.Raw(fmt.Sprintf(`
		WITH dates AS (SELECT generate_series(?::date - INTERVAL '6 days', ?::date, '1 day'::interval)::date AS d),
		keluar AS (SELECT DATE(tanggal) d, SUM(jml_penjualan+jml_mutasi_keluar+csr+promo+rusak+retur_ke_pabrik) tot
		           FROM stok_keluar_harians WHERE gudang_id IN (%s) GROUP BY DATE(tanggal))
		SELECT TO_CHAR(dates.d,'YYYY-MM-DD') tanggal, COALESCE(keluar.tot,0) jumlah
		FROM dates LEFT JOIN keluar ON dates.d = keluar.d ORDER BY dates.d`, ph),
		tanggal, tanggal).Scan(&res.DailyOutChart)

	// Packaging distribution
	r.db.Raw(fmt.Sprintf(`
		SELECT CONCAT(p.nama,' - ',p.kategori,' - ',p.kemasan) label,
		       SUM(sk.jml_penjualan+sk.jml_mutasi_keluar) value
		FROM stok_keluar_harians sk JOIN produks p ON p.id=sk.produk_id
		WHERE sk.gudang_id IN (%s) AND DATE(sk.tanggal)=?
		GROUP BY p.nama,p.kategori,p.kemasan ORDER BY value DESC`, ph), tanggal).Scan(&res.PackagingDistribution)

	// Rekap data
	r.db.Raw(fmt.Sprintf(`
		SELECT TO_CHAR(sm.tanggal,'YYYY-MM-DD') tanggal, p.kemasan,
		       COALESCE(SUM(sm.jml_dari_pabrik+sm.jml_dari_mutasi+sm.retur_konsumen),0) masuk,
		       COALESCE(SUM(sk.jml_penjualan+sk.jml_mutasi_keluar+sk.csr+sk.promo+sk.rusak+sk.retur_ke_pabrik),0) keluar,
		       COALESCE(SUM(sm.stok_akhir_baik),0) sisa
		FROM stok_masuk_harians sm
		LEFT JOIN stok_keluar_harians sk ON sm.tanggal=sk.tanggal AND sm.produk_id=sk.produk_id AND sm.gudang_id=sk.gudang_id
		JOIN produks p ON sm.produk_id=p.id
		WHERE sm.gudang_id IN (%s) AND DATE(sm.tanggal)=?
		GROUP BY TO_CHAR(sm.tanggal,'YYYY-MM-DD'),p.nama,p.kemasan,p.kategori ORDER BY p.nama`, ph), tanggal).Scan(&res.RekapData)

	// Activity logs
	r.db.Raw(fmt.Sprintf(`
		SELECT COALESCE(ms.created_by_id::text,'System') pic,
		       COALESCE(ms.tipe_mutasi,'Mutasi Stok') activity,
		       COALESCE(ms.status,'PENDING') status
		FROM mutasi_stoks ms
		WHERE ms.gudang_asal_id IN (%s) OR ms.gudang_tujuan_id IN (%s)
		ORDER BY ms.created_at DESC LIMIT 5`, ph, ph)).Scan(&res.ActivityLogs)

	// Pemasukan
	r.db.Raw(fmt.Sprintf(`
		SELECT EXTRACT(DAY FROM ms.tanggal)::int tanggal,
		       COALESCE(SUM(m.jumlah),0) dari_mutasi, COALESCE(SUM(m.jumlah),0) jumlah,
		       STRING_AGG(DISTINCT 'Dari '||g.nama,', ') nama_gudang
		FROM mutasi_stoks ms
		JOIN mutasi_stok_items m ON m.mutasi_stok_id=ms.id
		JOIN gudangs g ON ms.gudang_asal_id=g.id
		WHERE ms.gudang_tujuan_id IN (%s) AND DATE(ms.tanggal)=?
		GROUP BY EXTRACT(DAY FROM ms.tanggal) ORDER BY tanggal`, ph), tanggal).Scan(&res.Pemasukan)

	// Pengeluaran
	r.db.Raw(fmt.Sprintf(`
		SELECT EXTRACT(DAY FROM sk.tanggal)::int tanggal,
		       COALESCE(SUM(sk.jml_penjualan),0) penjualan, COALESCE(SUM(m.jumlah),0) mutasi,
		       COALESCE(SUM(sk.csr),0) csr, COALESCE(SUM(sk.promo),0) promo,
		       COALESCE(SUM(sk.rusak),0) rusak, COALESCE(SUM(sk.retur_ke_pabrik),0) retur_pabrik,
		       COALESCE(SUM(sk.jml_penjualan+COALESCE(m.jumlah,0)+sk.csr+sk.promo+sk.rusak+sk.retur_ke_pabrik),0) jumlah,
		       STRING_AGG(DISTINCT 'Ke '||g.nama,', ') ke_gudang
		FROM stok_keluar_harians sk
		LEFT JOIN mutasi_stoks ms ON ms.gudang_asal_id=sk.gudang_id AND DATE(ms.tanggal)=DATE(sk.tanggal)
		LEFT JOIN mutasi_stok_items m ON m.mutasi_stok_id=ms.id
		LEFT JOIN gudangs g ON ms.gudang_tujuan_id=g.id
		WHERE sk.gudang_id IN (%s) AND DATE(sk.tanggal)=?
		GROUP BY EXTRACT(DAY FROM sk.tanggal) ORDER BY tanggal`, ph), tanggal).Scan(&res.Pengeluaran)

	return res, nil
}

func (r *statistikRepository) GetStatistikBulanan(gudangIDs []string, bulan string) (*service.StatistikHarian, error) {
	res := &service.StatistikHarian{}
	ph := placeholders(gudangIDs)
	bulanDate := bulan + "-01"

	var produkMasuk, produkKeluar int
	var estimasiPenjualan float64
	var jumlahPengiriman int64

	r.db.Raw(fmt.Sprintf(`SELECT COALESCE(SUM(jml_dari_pabrik+jml_dari_mutasi+retur_konsumen),0)
		FROM stok_masuk_harians WHERE gudang_id IN (%s) AND DATE_TRUNC('month',tanggal)=?::date`, ph), bulanDate).Scan(&produkMasuk)

	r.db.Raw(fmt.Sprintf(`SELECT COALESCE(SUM(jml_penjualan+jml_mutasi_keluar+csr+promo+rusak+retur_ke_pabrik),0)
		FROM stok_keluar_harians WHERE gudang_id IN (%s) AND DATE_TRUNC('month',tanggal)=?::date`, ph), bulanDate).Scan(&produkKeluar)

	r.db.Raw(fmt.Sprintf(`SELECT COALESCE(SUM(o.total_harga),0) FROM orders o JOIN order_items oi ON o.id=oi.order_id
		WHERE oi.gudang_id IN (%s) AND o.status IN ('PAID','SELESAI') AND DATE_TRUNC('month',o.created_at)=?::date`, ph), bulanDate).Scan(&estimasiPenjualan)

	r.db.Raw(fmt.Sprintf(`SELECT COUNT(DISTINCT o.id) FROM orders o JOIN order_items oi ON o.id=oi.order_id
		WHERE oi.gudang_id IN (%s) AND o.status IN ('DIKIRIM','SELESAI') AND DATE_TRUNC('month',o.created_at)=?::date`, ph), bulanDate).Scan(&jumlahPengiriman)

	res.KpiCards = []service.KpiCard{
		{Title: "Produk Keluar", Value: strconv.Itoa(produkKeluar), Unit: "Dus", Icon: "package"},
		{Title: "Produk Masuk", Value: strconv.Itoa(produkMasuk), Unit: "Dus", Icon: "arrow-down-circle"},
		{Title: "Estimasi Penjualan", Value: "Rp" + formatRupiah(estimasiPenjualan), Unit: "", Icon: "credit-card"},
		{Title: "Jumlah Pengiriman", Value: strconv.FormatInt(jumlahPengiriman, 10), Unit: "", Icon: "truck"},
	}

	r.db.Raw(fmt.Sprintf(`
		WITH dates AS (SELECT generate_series(DATE_TRUNC('month',?::date),
		               DATE_TRUNC('month',?::date)+INTERVAL '1 month - 1 day','1 day'::interval)::date d),
		keluar AS (SELECT DATE(tanggal) d, SUM(jml_penjualan+jml_mutasi_keluar+csr+promo+rusak+retur_ke_pabrik) tot
		           FROM stok_keluar_harians WHERE gudang_id IN (%s) GROUP BY DATE(tanggal))
		SELECT TO_CHAR(dates.d,'YYYY-MM-DD') tanggal, COALESCE(keluar.tot,0) jumlah
		FROM dates LEFT JOIN keluar ON dates.d=keluar.d ORDER BY dates.d`, ph),
		bulanDate, bulanDate).Scan(&res.DailyOutChart)

	return res, nil
}

func (r *statistikRepository) GetLowStockAlert(gudangIDs []string, minStok int) ([]service.LowStockAlert, error) {
	var alerts []service.LowStockAlert
	ph := placeholders(gudangIDs)
	r.db.Raw(fmt.Sprintf(`
		SELECT g.nama nama_gudang, p.nama nama_produk, sm.stok_akhir_baik stok_saat,
		       ? minimum_stok,
		       CASE WHEN sm.stok_akhir_baik=0 THEN 'HABIS'
		            WHEN sm.stok_akhir_baik<=? THEN 'KRITIS' ELSE 'RENDAH' END status,
		       CASE WHEN sm.stok_akhir_baik=0 THEN 'Stok '||p.nama||' di '||g.nama||' sudah habis!'
		            ELSE 'Stok '||p.nama||' di '||g.nama||' tersisa '||sm.stok_akhir_baik||' unit' END message
		FROM stok_masuk_harians sm JOIN gudangs g ON sm.gudang_id=g.id JOIN produks p ON sm.produk_id=p.id
		WHERE sm.gudang_id IN (%s) AND sm.stok_akhir_baik<=?
		  AND sm.tanggal=(SELECT MAX(tanggal) FROM stok_masuk_harians sm2
		                  WHERE sm2.gudang_id=sm.gudang_id AND sm2.produk_id=sm.produk_id)
		ORDER BY sm.stok_akhir_baik ASC`, ph), minStok, minStok, minStok).Scan(&alerts)
	return alerts, nil
}

func formatRupiah(n float64) string {
	return strconv.FormatFloat(n, 'f', 0, 64)
}
