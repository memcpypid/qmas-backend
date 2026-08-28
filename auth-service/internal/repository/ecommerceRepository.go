package repository

import (
	"auth-service/internal/entity"
	"auth-service/internal/service"
	sessionstore "auth-service/internal/session"
	"context"

	"gorm.io/gorm"
)

type ecommerceRepository struct {
	db       *gorm.DB
	sessions *sessionstore.Store
}

func NewEcommerceRepository(db *gorm.DB, sessions *sessionstore.Store) service.EcommerceRepository {
	return &ecommerceRepository{db: db, sessions: sessions}
}

func (r *ecommerceRepository) FindByEmail(email string) (*entity.UserEcommerce, error) {
	var u entity.UserEcommerce
	err := r.db.Where("email = ?", email).First(&u).Error
	return &u, err
}

func (r *ecommerceRepository) FindByID(id string) (*entity.UserEcommerce, error) {
	var u entity.UserEcommerce
	err := r.db.Preload("DataUser").Preload("DataUser.Daerah").Preload("DataUser.Wilayah").
		Preload("DataUser.Agent").Preload("DataUser.Distributor").
		First(&u, "id = ?", id).Error
	return &u, err
}

func (r *ecommerceRepository) GetAll(limit, offset int) ([]entity.UserEcommerce, int64, error) {
	var list []entity.UserEcommerce
	var total int64
	r.db.Model(&entity.UserEcommerce{}).Count(&total)
	err := r.db.Preload("DataUser").Preload("DataUser.Daerah").Preload("DataUser.Wilayah").
		Preload("DataUser.Agent").Preload("DataUser.Distributor").
		Limit(limit).Offset(offset).Order("created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *ecommerceRepository) Create(u *entity.UserEcommerce) error {
	return r.db.Create(u).Error
}

func (r *ecommerceRepository) Update(u *entity.UserEcommerce) error {
	return r.db.Save(u).Error
}

func (r *ecommerceRepository) Delete(id string) error {
	return r.db.Delete(&entity.UserEcommerce{}, "id = ?", id).Error
}

func (r *ecommerceRepository) CreateDataUser(data *entity.DataUserEcommerce) error {
	return r.db.Create(data).Error
}

func (r *ecommerceRepository) FindByVerificationToken(token string) (*entity.UserEcommerce, error) {
	var u entity.UserEcommerce
	err := r.db.Where("verification_token = ?", token).First(&u).Error
	return &u, err
}

func (r *ecommerceRepository) DeleteBatch(ids []string) error {
	return r.db.Where("id IN ?", ids).Delete(&entity.UserEcommerce{}).Error
}

func (r *ecommerceRepository) FindDataUserByUserID(userID string) (*entity.DataUserEcommerce, error) {
	var data entity.DataUserEcommerce
	err := r.db.First(&data, "user_id = ?", userID).Error
	return &data, err
}

func (r *ecommerceRepository) FindUsersByDataUserIDs(dataUserIDs []string) ([]entity.UserEcommerce, error) {
	var list []entity.UserEcommerce
	err := r.db.Preload("DataUser").
		Joins("JOIN data_user_ecommerces ON data_user_ecommerces.user_id = user_ecommerces.id").
		Where("data_user_ecommerces.id IN ?", dataUserIDs).
		Find(&list).Error
	return list, err
}

func (r *ecommerceRepository) UpdateDataUser(data *entity.DataUserEcommerce) error {
	return r.db.Save(data).Error
}

func (r *ecommerceRepository) CreateAgen(a *entity.Agen) error {
	return r.db.Create(a).Error
}

func (r *ecommerceRepository) CreateDistributor(d *entity.Distributor) error {
	return r.db.Create(d).Error
}

func (r *ecommerceRepository) CreateSession(s *entity.Session) error {
	return r.sessions.Create(context.Background(), s)
}

func (r *ecommerceRepository) FindSessionByToken(hashed string) (*entity.Session, error) {
	return r.sessions.FindByToken(context.Background(), hashed)
}

func (r *ecommerceRepository) FindSessionByID(id, userID string) (*entity.Session, error) {
	return r.sessions.FindByID(context.Background(), id, userID)
}

func (r *ecommerceRepository) DeleteSessionByUserID(userID string) error {
	return r.sessions.DeleteByUserID(context.Background(), userID)
}
