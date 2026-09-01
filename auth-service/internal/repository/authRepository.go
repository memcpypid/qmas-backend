package repository

import (
	"auth-service/internal/entity"
	"auth-service/internal/service"
	sessionstore "auth-service/internal/session"
	"context"

	"gorm.io/gorm"
)

type authRepository struct {
	db       *gorm.DB
	sessions *sessionstore.Store
}

func NewAuthRepository(db *gorm.DB, sessions *sessionstore.Store) service.AuthRepository {
	return &authRepository{db: db, sessions: sessions}
}

func (r *authRepository) FindUserByEmail(email string) (*entity.UserAdmin, error) {
	var user entity.UserAdmin
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *authRepository) FindUserByID(id string) (*entity.UserAdmin, error) {
	var user entity.UserAdmin
	err := r.db.Preload("DataUser").Preload("DataUser.Wilayah").Preload("DataUser.Daerah").First(&user, "id = ?", id).Error
	return &user, err
}

func (r *authRepository) CreateUser(user *entity.UserAdmin) error {
	return r.db.Create(user).Error
}

func (r *authRepository) UpdateUser(user *entity.UserAdmin) error {
	return r.db.Save(user).Error
}

func (r *authRepository) DeleteUser(id string) error {
	return r.db.Delete(&entity.UserAdmin{}, "id = ?", id).Error
}

func (r *authRepository) GetAllUsers(limit, offset int) ([]entity.UserAdmin, int64, error) {
	var users []entity.UserAdmin
	var total int64
	r.db.Preload("DataUser").Model(&entity.UserAdmin{}).Count(&total)
	err := r.db.Preload("DataUser").Limit(limit).Offset(offset).Order("created_at DESC").Find(&users).Error
	return users, total, err
}

func (r *authRepository) CreateDataUser(data *entity.DataUserAdmin) error {
	return r.db.Create(data).Error
}

func (r *authRepository) FindDataUserByUserID(userID string) (*entity.DataUserAdmin, error) {
	var d entity.DataUserAdmin
	err := r.db.First(&d, "user_id = ?", userID).Error
	return &d, err
}

func (r *authRepository) UpdateDataUser(data *entity.DataUserAdmin) error {
	return r.db.Save(data).Error
}

func (r *authRepository) CreateSession(session *entity.Session) error {
	return r.sessions.Create(context.Background(), session)
}

func (r *authRepository) FindSessionByToken(hashedToken string) (*entity.Session, error) {
	return r.sessions.FindByToken(context.Background(), hashedToken)
}

func (r *authRepository) FindSessionByID(id, userID string) (*entity.Session, error) {
	return r.sessions.FindByID(context.Background(), id, userID)
}

func (r *authRepository) DeleteSessionByUserID(userID string) error {
	return r.sessions.DeleteByUserID(context.Background(), userID)
}

func (r *authRepository) DeleteSession(id string) error {
	return r.sessions.Delete(context.Background(), id)
}

func (r *authRepository) GetAllDaerah() ([]entity.Daerah, error) {
	var list []entity.Daerah
	err := r.db.Preload("Wilayah").Find(&list).Error
	return list, err
}

func (r *authRepository) GetDaerahByID(id string) (*entity.Daerah, error) {
	var d entity.Daerah
	err := r.db.Preload("Wilayah").First(&d, "id = ?", id).Error
	return &d, err
}

func (r *authRepository) GetDaerahByWilayahID(wilayahID string) ([]entity.Daerah, error) {
	var list []entity.Daerah
	err := r.db.Preload("Wilayah").Where("wilayah_id = ?", wilayahID).Find(&list).Error
	return list, err
}

func (r *authRepository) CreateDaerah(d *entity.Daerah) error {
	return r.db.Create(d).Error
}

func (r *authRepository) UpdateDaerah(d *entity.Daerah) error {
	return r.db.Save(d).Error
}

func (r *authRepository) DeleteDaerah(id string) error {
	return r.db.Delete(&entity.Daerah{}, "id = ?", id).Error
}

func (r *authRepository) FindWilayahByKode(kode string) (*entity.Wilayah, error) {
	var w entity.Wilayah
	err := r.db.Where("kode_wilayah = ?", kode).First(&w).Error
	return &w, err
}

func (r *authRepository) GetAllWilayah() ([]entity.Wilayah, error) {
	var list []entity.Wilayah
	err := r.db.Find(&list).Error
	return list, err
}

func (r *authRepository) GetWilayahByID(id string) (*entity.Wilayah, error) {
	var w entity.Wilayah
	err := r.db.First(&w, "id = ?", id).Error
	return &w, err
}

func (r *authRepository) CreateWilayah(w *entity.Wilayah) error {
	return r.db.Create(w).Error
}

func (r *authRepository) ImportWilayah(list []entity.Wilayah) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&list).Error
	})
}

func (r *authRepository) UpdateWilayah(w *entity.Wilayah) error {
	return r.db.Save(w).Error
}

func (r *authRepository) DeleteWilayah(id string) error {
	return r.db.Delete(&entity.Wilayah{}, "id = ?", id).Error
}
