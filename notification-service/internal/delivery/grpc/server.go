package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	notifproto "notification-service/notification-service/proto"
	"notification-service/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type NotificationServer struct {
	notifproto.UnimplementedNotificationServiceServer
	svc service.NotificationService
}

func (s *NotificationServer) SendToUser(ctx context.Context, req *notifproto.SendNotificationRequest) (*notifproto.SendNotificationResponse, error) {
	err := s.svc.SendToUser(service.SendToUserParams{
		UserID:           req.GetUserId(),
		UserType:         req.GetUserType(),
		Title:            req.GetTitle(),
		Body:             req.GetBody(),
		NotificationType: req.GetNotificationType(),
	})
	if err != nil {
		return &notifproto.SendNotificationResponse{Success: false, Message: err.Error()}, nil
	}
	return &notifproto.SendNotificationResponse{Success: true, Message: "Notifikasi berhasil dikirim"}, nil
}

var listener net.Listener
var grpcServer *grpc.Server

func InitGRPCServer(svc service.NotificationService) error {
	addr := os.Getenv("GRPC_NOTIFICATION")
	if addr == "" {
		return fmt.Errorf("GRPC_NOTIFICATION env tidak diset")
	}
	var err error
	listener, err = net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("gagal listen: %v", err)
	}
	grpcServer = grpc.NewServer()
	notifproto.RegisterNotificationServiceServer(grpcServer, &NotificationServer{svc: svc})
	reflection.Register(grpcServer)
	return nil
}

func StartGRPCServer() {
	log.Println("gRPC Notification Service running on", os.Getenv("GRPC_NOTIFICATION"))
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("gagal serve: %v", err)
	}
}

func StopGRPCServer() {
	if grpcServer != nil {
		grpcServer.GracefulStop()
	}
}
