package pb

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"devegopers-svc-notifications/internal/application"
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/infrastructure/persistence"
)

type Server struct {
	UnimplementednotificationServiceServer

	createService application.CreateService
	updateService application.UpdateService
	deleteService application.DeleteService
	getService    application.GetService
	listService   application.ListService
}

func NewServer(
	createService application.CreateService,
	updateService application.UpdateService,
	deleteService application.DeleteService,
	getService application.GetService,
	listService application.ListService,
) *Server {
	return &Server{
		createService: createService,
		updateService: updateService,
		deleteService: deleteService,
		getService:    getService,
		listService:   listService,
	}
}

func (s *Server) Create(ctx context.Context, req *CreatenotificationRequest) (*CreatenotificationResponse, error) {
	if err := s.createService.Do(req.GetId(), req.GetSlug(), req.GetDescription(), req.GetTags()); err != nil {
		return nil, grpcError(err)
	}

	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &CreatenotificationResponse{notification: notificationToProto(model)}, nil
}

func (s *Server) Update(ctx context.Context, req *UpdatenotificationRequest) (*UpdatenotificationResponse, error) {
	if err := s.updateService.Do(req.GetId(), req.GetSlug(), req.GetDescription(), req.GetTags()); err != nil {
		return nil, grpcError(err)
	}

	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &UpdatenotificationResponse{notification: notificationToProto(model)}, nil
}

func (s *Server) Delete(ctx context.Context, req *DeletenotificationRequest) (*DeletenotificationResponse, error) {
	if err := s.deleteService.Do(req.GetId()); err != nil {
		return nil, grpcError(err)
	}
	return &DeletenotificationResponse{Deleted: true}, nil
}

func (s *Server) Get(ctx context.Context, req *GetnotificationRequest) (*GetnotificationResponse, error) {
	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &GetnotificationResponse{notification: notificationToProto(model)}, nil
}

func (s *Server) List(ctx context.Context, req *ListnotificationsRequest) (*ListnotificationsResponse, error) {
	items, err := s.listService.Do()
	if err != nil {
		return nil, grpcError(err)
	}

	response := &ListnotificationsResponse{notifications: make([]*notification, 0, len(items))}
	for _, item := range items {
		response.notifications = append(response.notifications, notificationToProto(item))
	}
	return response, nil
}

func notificationToProto(model models.notification) *notification {
	return &notification{
		Id:          model.Id,
		Slug:        model.Slug,
		Description: model.Description,
		Tags:        model.Tags,
		CreatedAt:   timestamppb.New(model.CreatedAt),
		UpdatedAt:   timestamppb.New(model.UpdatedAt),
	}
}

func grpcError(err error) error {
	if errors.Is(err, persistence.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.InvalidArgument, err.Error())
}
