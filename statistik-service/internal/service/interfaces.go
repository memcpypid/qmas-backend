package service

type StatistikHarian struct {
	KpiCards              []KpiCard              `json:"kpi_cards"`
	DailyOutChart         []DailyOutChart        `json:"daily_out_chart"`
	PackagingDistribution []PackagingDistribution `json:"packaging_distribution"`
	RekapData             []RekapData            `json:"rekap_data"`
	ActivityLogs          []ActivityLog          `json:"activity_logs"`
	Pemasukan             []PemasukanData        `json:"pemasukan"`
	Pengeluaran           []PengeluaranData      `json:"pengeluaran"`
}

type KpiCard struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Unit  string `json:"unit"`
	Icon  string `json:"icon"`
}

type DailyOutChart struct {
	Tanggal string `json:"tanggal"`
	Jumlah  int    `json:"jumlah"`
}

type PackagingDistribution struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

type RekapData struct {
	Tanggal string `json:"tanggal"`
	Kemasan string `json:"kemasan"`
	Masuk   int    `json:"masuk"`
	Keluar  int    `json:"keluar"`
	Sisa    int    `json:"sisa"`
}

type ActivityLog struct {
	PIC      string `json:"pic"`
	Activity string `json:"activity"`
	Status   string `json:"status"`
}

type PemasukanData struct {
	Tanggal       int    `json:"tanggal"`
	DariPabrik    int    `json:"dariPabrik"`
	DariMutasi    int    `json:"dariMutasi"`
	NamaGudang    string `json:"namaGudang"`
	ReturKonsumen int    `json:"returKonsumen"`
	Jumlah        int    `json:"jumlah"`
	StokBaik      int    `json:"stokBaik"`
	StokRusak     int    `json:"stokRusak"`
	TotalStok     int    `json:"totalStok"`
}

type PengeluaranData struct {
	Tanggal     int    `json:"tanggal"`
	Penjualan   int    `json:"penjualan"`
	Mutasi      int    `json:"mutasi"`
	KeGudang    string `json:"keGudang"`
	CSR         int    `json:"csr"`
	Promo       int    `json:"promo"`
	Rusak       int    `json:"rusak"`
	ReturPabrik int    `json:"returPabrik"`
	Jumlah      int    `json:"jumlah"`
}

type LowStockAlert struct {
	NamaGudang string `json:"nama_gudang"`
	NamaProduk string `json:"nama_produk"`
	StokSaat   int    `json:"stok_saat_ini"`
	MinStok    int    `json:"minimum_stok"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

type StatistikRepository interface {
	GetGudangIDsByUserID(userID string) ([]string, error)
	GetStatistikHarian(gudangIDs []string, tanggal string) (*StatistikHarian, error)
	GetStatistikBulanan(gudangIDs []string, bulan string) (*StatistikHarian, error)
	GetLowStockAlert(gudangIDs []string, minStok int) ([]LowStockAlert, error)
}

type StatistikService interface {
	GetHarian(userID, tanggal string) (*StatistikHarian, error)
	GetBulanan(userID, bulan string) (*StatistikHarian, error)
	GetLowStockAlert(userID string, minStok int) ([]LowStockAlert, error)
}
