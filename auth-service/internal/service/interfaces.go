package service

import "auth-service/internal/entity"

type AuthRepository interface {
	FindUserByEmail(email string) (*entity.UserAdmin, error)
	FindUserByID(id string) (*entity.UserAdmin, error)
	CreateUser(user *entity.UserAdmin) error
	UpdateUser(user *entity.UserAdmin) error
	DeleteUser(id string) error
	GetAllUsers(limit, offset int) ([]entity.UserAdmin, int64, error)

	CreateDataUser(data *entity.DataUserAdmin) error
	FindDataUserByUserID(userID string) (*entity.DataUserAdmin, error)
	UpdateDataUser(data *entity.DataUserAdmin) error

	CreateSession(session *entity.Session) error
	FindSessionByToken(hashedToken string) (*entity.Session, error)
	FindSessionByID(id, userID string) (*entity.Session, error)
	DeleteSessionByUserID(userID string) error
	DeleteSession(id string) error

	GetAllDaerah() ([]entity.Daerah, error)
	GetDaerahByID(id string) (*entity.Daerah, error)
	GetDaerahByWilayahID(wilayahID string) ([]entity.Daerah, error)
	CreateDaerah(d *entity.Daerah) error
	UpdateDaerah(d *entity.Daerah) error
	DeleteDaerah(id string) error
	FindWilayahByKode(kode string) (*entity.Wilayah, error)

	GetAllWilayah() ([]entity.Wilayah, error)
	GetWilayahByID(id string) (*entity.Wilayah, error)
	CreateWilayah(w *entity.Wilayah) error
	ImportWilayah(list []entity.Wilayah) error
	UpdateWilayah(w *entity.Wilayah) error
	DeleteWilayah(id string) error
}

type AuthService interface {
	Login(email, password, userAgent, ip string) (accessToken, rawRefreshToken string, err error)
	Logout(userID, sessionID string) error
	RefreshToken(rawRefreshToken, userAgent, ip string) (newAccessToken, newRawRefreshToken string, err error)
	Register(input RegisterInput, callerIsAdmin bool) (*entity.UserAdmin, error)
	GetAllUsers(callerID string, limit, offset int) ([]entity.UserAdmin, int64, error)
	GetUserByID(userID string) (*entity.UserAdmin, error)
	UpdateUser(userID string, input RegisterInput, callerIsAdmin bool) (*entity.UserAdmin, error)
	DeleteUser(userID string) error
}

type RegisterInput struct {
	Email        string
	Password     string
	Role         string
	Verified     bool
	NamaDepan    string
	NamaBelakang string
	NoWA         string
	Alamat       string
	DaerahID     string
	WilayahID    string
}

// --- Ecommerce ---

type EcommerceRepository interface {
	FindByEmail(email string) (*entity.UserEcommerce, error)
	FindByID(id string) (*entity.UserEcommerce, error)
	FindByVerificationToken(token string) (*entity.UserEcommerce, error)
	GetAll(limit, offset int) ([]entity.UserEcommerce, int64, error)
	Create(user *entity.UserEcommerce) error
	Update(user *entity.UserEcommerce) error
	Delete(id string) error
	DeleteBatch(ids []string) error
	CreateDataUser(data *entity.DataUserEcommerce) error
	FindDataUserByUserID(userID string) (*entity.DataUserEcommerce, error)
	FindUsersByDataUserIDs(dataUserIDs []string) ([]entity.UserEcommerce, error)
	UpdateDataUser(data *entity.DataUserEcommerce) error
	CreateAgen(a *entity.Agen) error
	CreateDistributor(d *entity.Distributor) error
	CreateSession(s *entity.Session) error
	FindSessionByToken(hashed string) (*entity.Session, error)
	FindSessionByID(id, userID string) (*entity.Session, error)
	DeleteSessionByUserID(userID string) error
}

type EcommerceService interface {
	Login(email, password, userAgent, ip string) (accessToken, rawRefreshToken string, err error)
	Logout(userID, sessionID string) error
	RefreshToken(rawRefreshToken, userAgent, ip string) (newAccessToken, newRawRefreshToken string, err error)
	Register(input RegisterEcommerceInput) (*entity.UserEcommerce, error)
	GetAll(limit, offset int) ([]entity.UserEcommerce, int64, error)
	GetByID(id string) (*entity.UserEcommerce, error)
	Update(id string, input RegisterEcommerceInput) (*entity.UserEcommerce, error)
	Delete(id string) error
	VerifikasiAkun(token string) error
	GetUserAuth(userID string) (*entity.UserEcommerce, error)
	DeleteBatch(ids []string) error
	GetByDataUserIDs(dataUserIDs []string) ([]entity.UserEcommerce, error)
}

type RegisterEcommerceInput struct {
	Email             string
	Password          string
	Role              string
	Verified          bool
	NamaDepan         string
	NamaBelakang      string
	NoWA              string
	Alamat            string
	DaerahID          string
	WilayahID         string
	KategoriHargaID   string
	GudangID          string
	NamaAgen          string
	AlamatAgen        string
	NamaDistributor   string
	AlamatDistributor string
}
