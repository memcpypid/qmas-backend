package service

import (
	"auth-service/internal/entity"
	"auth-service/internal/utils"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type ecommerceService struct {
	repo EcommerceRepository
}

func NewEcommerceService(repo EcommerceRepository) EcommerceService {
	return &ecommerceService{repo: repo}
}

func (s *ecommerceService) Login(email, password, userAgent, ip string) (string, string, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", "", errors.New("email tidak ditemukan")
	}
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("password salah")
	}

	sessionID := uuid.New()
	rawRefreshToken := utils.GenerateRandomString(64)
	hashed := utils.HashToken(rawRefreshToken)
	session := &entity.Session{
		ID:           sessionID,
		UserID:       user.ID,
		RefreshToken: hashed,
		UserAgent:    userAgent,
		IP:           ip,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(utils.RefreshTokenExpire()),
	}
	if err = s.repo.CreateSession(session); err != nil {
		return "", "", err
	}

	accessToken, err := utils.GenerateAccessToken(user.ID.String(), user.Role, sessionID.String(), false)
	if err != nil {
		return "", "", err
	}

	now := time.Now()
	user.LastLogin = &now
	s.repo.Update(user)
	return accessToken, rawRefreshToken, nil
}

func (s *ecommerceService) Logout(userID, sessionID string) error {
	return s.repo.DeleteSessionByUserID(userID)
}

func (s *ecommerceService) RefreshToken(rawRefreshToken, userAgent, ip string) (string, string, error) {
	hashed := utils.HashToken(rawRefreshToken)
	session, err := s.repo.FindSessionByToken(hashed)
	if err != nil || !session.IsActive || time.Now().After(session.ExpiresAt) {
		return "", "", errors.New("refresh token tidak valid")
	}
	user, err := s.repo.FindByID(session.UserID.String())
	if err != nil {
		return "", "", errors.New("user tidak ditemukan")
	}

	s.repo.DeleteSessionByUserID(user.ID.String())

	newSessionID := uuid.New()
	newRaw := utils.GenerateRandomString(64)
	newSession := &entity.Session{
		ID:           newSessionID,
		UserID:       user.ID,
		RefreshToken: utils.HashToken(newRaw),
		UserAgent:    userAgent,
		IP:           ip,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(utils.RefreshTokenExpire()),
	}
	s.repo.CreateSession(newSession)

	newAccess, err := utils.GenerateAccessToken(user.ID.String(), user.Role, newSessionID.String(), false)
	if err != nil {
		return "", "", err
	}
	return newAccess, newRaw, nil
}

func (s *ecommerceService) Register(input RegisterEcommerceInput) (*entity.UserEcommerce, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &entity.UserEcommerce{
		ID:       uuid.New(),
		Email:    input.Email,
		Password: string(hashed),
		Role:     input.Role,
		Verified: input.Verified,
	}
	if input.KategoriHargaID != "" {
		id, err := uuid.Parse(input.KategoriHargaID)
		if err == nil {
			user.KategoriHargaID = &id
		}
	}
	if input.GudangID != "" {
		id, err := uuid.Parse(input.GudangID)
		if err == nil {
			user.GudangID = &id
		}
	}
	if err = s.repo.Create(user); err != nil {
		return nil, err
	}

	daerahID, _ := uuid.Parse(input.DaerahID)
	wilayahID, _ := uuid.Parse(input.WilayahID)
	dataUser := &entity.DataUserEcommerce{
		ID:           uuid.New(),
		UserID:       user.ID,
		NamaDepan:    input.NamaDepan,
		NamaBelakang: input.NamaBelakang,
		NoWA:         input.NoWA,
		Alamat:       input.Alamat,
		DaerahID:     daerahID,
		WilayahID:    wilayahID,
	}
	if err = s.repo.CreateDataUser(dataUser); err != nil {
		return nil, err
	}

	if input.NamaAgen != "" {
		s.repo.CreateAgen(&entity.Agen{
			ID:         uuid.New(),
			UserDataID: dataUser.ID,
			NamaAgen:   input.NamaAgen,
			AlamatAgen: input.AlamatAgen,
		})
	}
	if input.NamaDistributor != "" {
		s.repo.CreateDistributor(&entity.Distributor{
			ID:                uuid.New(),
			UserDataID:        dataUser.ID,
			NamaDepan:         input.NamaDistributor,
			AlamatDistributor: input.AlamatDistributor,
		})
	}

	user.DataUser = *dataUser
	return user, nil
}

func (s *ecommerceService) GetAll(limit, offset int) ([]entity.UserEcommerce, int64, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *ecommerceService) GetByID(id string) (*entity.UserEcommerce, error) {
	return s.repo.FindByID(id)
}

func (s *ecommerceService) Update(id string, input RegisterEcommerceInput) (*entity.UserEcommerce, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if input.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashed)
	}
	user.Email = input.Email
	user.Role = input.Role
	user.Verified = input.Verified
	if input.KategoriHargaID != "" {
		kid, _ := uuid.Parse(input.KategoriHargaID)
		user.KategoriHargaID = &kid
	}
	if input.GudangID != "" {
		gid, _ := uuid.Parse(input.GudangID)
		user.GudangID = &gid
	}
	if err = s.repo.Update(user); err != nil {
		return nil, err
	}
	dataUser, err := s.repo.FindDataUserByUserID(id)
	if err == nil {
		daerahID, _ := uuid.Parse(input.DaerahID)
		wilayahID, _ := uuid.Parse(input.WilayahID)
		dataUser.NamaDepan = input.NamaDepan
		dataUser.NamaBelakang = input.NamaBelakang
		dataUser.NoWA = input.NoWA
		dataUser.Alamat = input.Alamat
		dataUser.DaerahID = daerahID
		dataUser.WilayahID = wilayahID
		s.repo.UpdateDataUser(dataUser)
	}
	return user, nil
}

func (s *ecommerceService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *ecommerceService) VerifikasiAkun(token string) error {
	user, err := s.repo.FindByVerificationToken(token)
	if err != nil {
		return errors.New("token verifikasi tidak valid atau sudah digunakan")
	}
	if user.Verified {
		return errors.New("akun sudah terverifikasi")
	}
	user.Verified = true
	user.VerificationToken = ""
	user.TokenExpiredAt = nil
	return s.repo.Update(user)
}

func (s *ecommerceService) GetUserAuth(userID string) (*entity.UserEcommerce, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}
	return user, nil
}

func (s *ecommerceService) DeleteBatch(ids []string) error {
	if len(ids) == 0 {
		return errors.New("daftar ID tidak boleh kosong")
	}
	return s.repo.DeleteBatch(ids)
}

func (s *ecommerceService) GetByDataUserIDs(dataUserIDs []string) ([]entity.UserEcommerce, error) {
	if len(dataUserIDs) == 0 {
		return nil, nil
	}
	return s.repo.FindUsersByDataUserIDs(dataUserIDs)
}
