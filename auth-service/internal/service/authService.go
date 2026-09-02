package service

import (
	"auth-service/internal/entity"
	"auth-service/internal/utils"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	repo AuthRepository
}

func NewAuthService(repo AuthRepository) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Login(email, password, userAgent, ip string) (string, string, error) {
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return "", "", errors.New("email atau password salah")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("email atau password salah")
	}
	if !user.Verified {
		return "", "", errors.New("akun belum diverifikasi")
	}
	s.repo.DeleteSessionByUserID(user.ID.String())
	rawRefreshToken := utils.GenerateRandomString(64)
	hashedRefreshToken := utils.HashToken(rawRefreshToken)
	session := &entity.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: hashedRefreshToken,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(utils.RefreshTokenExpire()),
		UserAgent:    userAgent,
		IP:           ip,
		IsActive:     true,
	}
	if err := s.repo.CreateSession(session); err != nil {
		return "", "", err
	}
	now := time.Now()
	user.LastLogin = &now
	s.repo.UpdateUser(user)
	accessToken, err := utils.GenerateAccessToken(user.ID.String(), user.Role, session.ID.String(), user.IsAdmin)
	return accessToken, rawRefreshToken, err
}

func (s *authService) Logout(userID, sessionID string) error {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteSessionByUserID(userID); err != nil {
		return err
	}
	now := time.Now()
	user.LastLogout = &now
	return s.repo.UpdateUser(user)
}

func (s *authService) RefreshToken(rawRefreshToken, userAgent, ip string) (string, string, error) {
	hashedToken := utils.HashToken(rawRefreshToken)
	oldSession, err := s.repo.FindSessionByToken(hashedToken)
	if err != nil {
		return "", "", errors.New("token tidak valid")
	}
	if oldSession.ExpiresAt.Before(time.Now()) {
		return "", "", errors.New("refresh token kadaluarsa")
	}
	if oldSession.UserAgent != "" && oldSession.UserAgent != userAgent {
		return "", "", errors.New("perangkat tidak dikenali")
	}
	user, err := s.repo.FindUserByID(oldSession.UserID.String())
	if err != nil {
		return "", "", err
	}
	s.repo.DeleteSession(oldSession.ID.String())
	newRaw := utils.GenerateRandomString(64)
	newHashed := utils.HashToken(newRaw)
	newSession := &entity.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: newHashed,
		UserAgent:    userAgent,
		IP:           ip,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(utils.RefreshTokenExpire()),
	}
	if err := s.repo.CreateSession(newSession); err != nil {
		return "", "", err
	}
	accessToken, err := utils.GenerateAccessToken(user.ID.String(), user.Role, newSession.ID.String(), user.IsAdmin)
	return accessToken, newRaw, err
}

func (s *authService) Register(input RegisterInput, callerIsAdmin bool) (*entity.UserAdmin, error) {
	if input.Role == "admin_pusat" && !callerIsAdmin {
		return nil, errors.New("tidak memiliki izin")
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &entity.UserAdmin{
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     input.Role,
		Verified: input.Verified,
	}
	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}
	daerahID := uuid.MustParse(input.DaerahID)
	wilayahID := uuid.MustParse(input.WilayahID)
	dataUser := &entity.DataUserAdmin{
		UserID: user.ID, NamaDepan: input.NamaDepan,
		NamaBelakang: input.NamaBelakang, NoWA: input.NoWA,
		Alamat: input.Alamat, DaerahID: daerahID, WilayahID: wilayahID,
	}
	if err := s.repo.CreateDataUser(dataUser); err != nil {
		s.repo.DeleteUser(user.ID.String())
		return nil, err
	}
	return user, nil
}

func (s *authService) GetAllUsers(callerID string, limit, offset int) ([]entity.UserAdmin, int64, error) {
	return s.repo.GetAllUsers(limit, offset)
}

func (s *authService) GetUserByID(userID string) (*entity.UserAdmin, error) {
	return s.repo.FindUserByID(userID)
}

func (s *authService) UpdateUser(userID string, input RegisterInput, callerIsAdmin bool) (*entity.UserAdmin, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	if input.Password != "" {
		hashed, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		user.Password = string(hashed)
	}
	user.Email = input.Email
	user.Role = input.Role
	user.Verified = input.Verified
	if err := s.repo.UpdateUser(user); err != nil {
		return nil, err
	}
	dataUser, err := s.repo.FindDataUserByUserID(userID)
	if err != nil {
		return nil, err
	}
	dataUser.NamaDepan = input.NamaDepan
	dataUser.NamaBelakang = input.NamaBelakang
	dataUser.NoWA = input.NoWA
	dataUser.Alamat = input.Alamat
	dataUser.DaerahID = uuid.MustParse(input.DaerahID)
	dataUser.WilayahID = uuid.MustParse(input.WilayahID)
	s.repo.UpdateDataUser(dataUser)
	return user, nil
}

func (s *authService) DeleteUser(userID string) error {
	return s.repo.DeleteUser(userID)
}
