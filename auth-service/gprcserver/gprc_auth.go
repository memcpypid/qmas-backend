package gprcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"auth-service/auth-service/proto"
	"auth-service/config"

	"auth-service/model"
	"auth-service/utils"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	proto.UnimplementedAuthServiceServer
}

func (s *AuthServer) ValidateAccessToken(ctx context.Context, req *proto.ValidateRequest) (*proto.ValidateResponse, error) {
	tokenStr := req.GetToken()

	claims, err := utils.ParseToken(tokenStr)
	if err != nil {
		return &proto.ValidateResponse{
			Valid:   false,
			Message: "Token tidak valid",
		}, nil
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
	userID := req.GetUserID()

	var user model.User
	err := config.DB.Preload("DataUser").
		Preload("DataUser.Wilayah").
		Preload("DataUser.Daerah").
		First(&user, "id = ?", userID).Error
	if err != nil {
		return &proto.UserDataResponse{
			// Data
			NamaDepan:    user.DataUser.NamaDepan,
			NamaBelakang: user.DataUser.NamaBelakang,
			NoWA:         user.DataUser.NoWA,
			Email:        user.Email,
			Alamat:       user.DataUser.Alamat,
			NamaDaerah:   user.DataUser.Daerah.NamaDaerah,
			NamaWilayah:  user.DataUser.Wilayah.NamaWilayah,
			// Response
			Valid:   true,
			Message: "Berhasil Mengambi Data!",
			Error:   "",
		}, nil
	} else {
		return &proto.UserDataResponse{
			// Response
			Valid:   false,
			Message: "Gagal Mengambi Data!",
			Error:   err.Error(),
		}, nil
	}

}
func (s *AuthServer) UserDataList(ctx context.Context, req *proto.UserDataRequestList) (*proto.UserDataResponseList, error) {
	if len(req.UserID) == 0 {
		return &proto.UserDataResponseList{
			Users: map[string]*proto.UserDataResponse{},
		}, nil
	}
	var users []model.User
	if err := config.DB.Preload("DataUser").
		Preload("DataUser.Daerah").
		Preload("DataUser.Wilayah").
		Where("id IN ?", req.UserID).
		Find(&users).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal mengambil data user: %v", err)
	}
	userMap := make(map[string]*proto.UserDataResponse)
	for _, u := range users {
		userMap[string(u.ID.String())] = &proto.UserDataResponse{
			NamaDepan:    u.DataUser.NamaDepan,
			NamaBelakang: u.DataUser.NamaBelakang,
			NoWA:         u.DataUser.NoWA,
			Email:        u.Email,
			Alamat:       u.DataUser.Alamat,
			NamaDaerah:   u.DataUser.Daerah.NamaDaerah,
			NamaWilayah:  u.DataUser.Wilayah.NamaWilayah,
		}
	}
	return &proto.UserDataResponseList{
		Users: userMap,
	}, nil
}

var listener net.Listener
var grpcServer *grpc.Server

// Inisialisasi GRPC server (hanya setup)
func InitGRPCServer() error {
	var err error
	listener, err = net.Listen("tcp", os.Getenv("GRPC_AUTH"))
	if err != nil {
		return fmt.Errorf("gagal listen: %v", err)
	}

	grpcServer = grpc.NewServer()

	// Register service
	proto.RegisterAuthServiceServer(grpcServer, &AuthServer{})

	return nil
}

// Jalankan server
func StartGRPCServer() {
	log.Println("gRPC Auth Service running on port 50051")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("gagal serve: %v", err)
	}
}

// Fungsi untuk menutup server (jika diperlukan di main atau defer)
func StopGRPCServer() {
	if grpcServer != nil {
		grpcServer.GracefulStop()
		log.Println("gRPC Auth Service stopped.")
	}
}
