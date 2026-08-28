package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"auth-service/internal/entity"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Store struct{ client *redis.Client }

func NewStore(client *redis.Client) *Store { return &Store{client: client} }

func sessionKey(id string) string  { return "auth:session:" + id }
func tokenKey(token string) string { return "auth:refresh:" + token }
func userKey(id string) string     { return "auth:user-sessions:" + id }

func (s *Store) Create(ctx context.Context, value *entity.Session) error {
	ttl := time.Until(value.ExpiresAt)
	if ttl <= 0 {
		return errors.New("session sudah kedaluwarsa")
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	p := s.client.TxPipeline()
	p.Set(ctx, sessionKey(value.ID.String()), payload, ttl)
	p.Set(ctx, tokenKey(value.RefreshToken), value.ID.String(), ttl)
	p.SAdd(ctx, userKey(value.UserID.String()), value.ID.String())
	p.Expire(ctx, userKey(value.UserID.String()), ttl)
	_, err = p.Exec(ctx)
	return err
}

func (s *Store) FindByID(ctx context.Context, id, userID string) (*entity.Session, error) {
	payload, err := s.client.Get(ctx, sessionKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, gorm.ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	var value entity.Session
	if err := json.Unmarshal(payload, &value); err != nil {
		return nil, err
	}
	if value.UserID.String() != userID || !value.IsActive {
		return nil, gorm.ErrRecordNotFound
	}
	return &value, nil
}

func (s *Store) FindByToken(ctx context.Context, token string) (*entity.Session, error) {
	id, err := s.client.Get(ctx, tokenKey(token)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, gorm.ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	payload, err := s.client.Get(ctx, sessionKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, gorm.ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	var value entity.Session
	if err := json.Unmarshal(payload, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func (s *Store) Delete(ctx context.Context, id string) error {
	payload, err := s.client.Get(ctx, sessionKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	var value entity.Session
	if err := json.Unmarshal(payload, &value); err != nil {
		return err
	}
	p := s.client.TxPipeline()
	p.Del(ctx, sessionKey(id), tokenKey(value.RefreshToken))
	p.SRem(ctx, userKey(value.UserID.String()), id)
	_, err = p.Exec(ctx)
	return err
}

func (s *Store) DeleteByUserID(ctx context.Context, userID string) error {
	ids, err := s.client.SMembers(ctx, userKey(userID)).Result()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.Delete(ctx, id); err != nil {
			return fmt.Errorf("hapus session %s: %w", id, err)
		}
	}
	return s.client.Del(ctx, userKey(userID)).Err()
}
