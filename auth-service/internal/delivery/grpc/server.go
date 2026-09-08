package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"auth-service/auth-service/proto"
	"auth-service/internal/entity"
	"auth-service/internal/utils"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type AuthServer struct {
	proto.UnimplementedAuthServiceServer
	db *gorm.DB
}

func (s *AuthServer) ValidateAccessToken(ctx context.Context, req *proto.ValidateRequest) (*proto.ValidateResponse, error) {
	claims, err := utils.ParseToken(req.GetToken())
	if err != nil {
		return &proto.ValidateResponse{Valid: false, Message: "Token tidak valid"}, nil
	}
	return &proto.ValidateResponse{
		UserId:  claims.UserID,
		Role:    claims.Role,
		IsAdmin: claims.IsAdmin,
		Valid:   true,
		Message: "Token valid",
	}, nil
}

func (s *AuthServer) UserData(ctx context.Context, req *proto.UserDataRequest) (*proto.UserDataResponse, error) {
	var user entity.UserAdmin
	err := s.db.Preload("DataUser").
		Preload("DataUser.Wilayah").
		Preload("DataUser.Daerah").
		First(&user, "id = ?", req.GetUserID()).Error
	if err != nil {
		return &proto.UserDataResponse{Valid: false, Message: "Gagal mengambil data", Error: err.Error()}, nil
	}
	return &proto.UserDataResponse{
		NamaDepan:    user.DataUser.NamaDepan,
		NamaBelakang: user.DataUser.NamaBelakang,
		NoWA:         user.DataUser.NoWA,
		Email:        user.Email,
		Alamat:       user.DataUser.Alamat,
		NamaDaerah:   user.DataUser.Daerah.NamaDaerah,
		NamaWilayah:  user.DataUser.Wilayah.NamaWilayah,
		Role:         user.Role,
		Valid:        true,
		Message:      "Berhasil!",
	}, nil
}

func (s *AuthServer) UserDataList(ctx context.Context, req *proto.UserDataRequestList) (*proto.UserDataResponseList, error) {
	if len(req.UserID) == 0 {
		return &proto.UserDataResponseList{Users: map[string]*proto.UserDataResponse{}}, nil
	}
	var users []entity.UserAdmin
	if err := s.db.Preload("DataUser").Preload("DataUser.Daerah").Preload("DataUser.Wilayah").
		Where("id IN ?", req.UserID).Find(&users).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	userMap := make(map[string]*proto.UserDataResponse)
	for _, u := range users {
		userMap[u.ID.String()] = &proto.UserDataResponse{
			NamaDepan:    u.DataUser.NamaDepan,
			NamaBelakang: u.DataUser.NamaBelakang,
			NoWA:         u.DataUser.NoWA,
			Email:        u.Email,
			Alamat:       u.DataUser.Alamat,
			NamaDaerah:   u.DataUser.Daerah.NamaDaerah,
			NamaWilayah:  u.DataUser.Wilayah.NamaWilayah,
			Role:         u.Role,
		}
	}
	return &proto.UserDataResponseList{Users: userMap}, nil
}

// EcommerceUserDataList — domain terpisah dari UserDataList (admin). Query
// PERSIS sama dengan ecommerceRepository.FindUsersByDataUserIDs (dipakai
// jalur HTTP /internal/ecommerce-user/by-ids) supaya hasil HTTP & gRPC identik.
func (s *AuthServer) EcommerceUserDataList(ctx context.Context, req *proto.EcommerceUserDataRequestList) (*proto.EcommerceUserDataResponseList, error) {
	if len(req.DataUserID) == 0 {
		return &proto.EcommerceUserDataResponseList{Users: map[string]*proto.EcommerceUserInfo{}}, nil
	}
	var list []entity.UserEcommerce
	if err := s.db.Preload("DataUser").
		Joins("JOIN data_user_ecommerces ON data_user_ecommerces.user_id = user_ecommerces.id").
		Where("data_user_ecommerces.id IN ?", req.DataUserID).
		Find(&list).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	userMap := make(map[string]*proto.EcommerceUserInfo, len(list))
	for _, u := range list {
		userMap[u.DataUser.ID.String()] = &proto.EcommerceUserInfo{
			NamaDepan:    u.DataUser.NamaDepan,
			NamaBelakang: u.DataUser.NamaBelakang,
			NoWA:         u.DataUser.NoWA,
			Email:        u.Email,
		}
	}
	return &proto.EcommerceUserDataResponseList{Users: userMap}, nil
}

var listener net.Listener
var grpcServer *grpc.Server

func InitGRPCServer(db *gorm.DB) error {
	var err error
	listener, err = net.Listen("tcp", os.Getenv("GRPC_AUTH"))
	if err != nil {
		return fmt.Errorf("gagal listen: %v", err)
	}
	grpcServer = grpc.NewServer()
	proto.RegisterAuthServiceServer(grpcServer, &AuthServer{db: db})
	reflection.Register(grpcServer)
	return nil
}

func StartGRPCServer() {
	log.Println("gRPC Auth Service running on", os.Getenv("GRPC_AUTH"))
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("gagal serve: %v", err)
	}
}

func StopGRPCServer() {
	if grpcServer != nil {
		grpcServer.GracefulStop()
	}
}
