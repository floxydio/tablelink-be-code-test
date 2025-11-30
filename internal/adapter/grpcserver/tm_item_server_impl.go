package grpcserver

import (
	"context"
	"log"
	"time"

	pb "table_link_be/api/grpc/gen/go/proto/tm_item"
	"table_link_be/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TMItemServerImpl struct {
	pb.UnimplementedTMItemDataServiceServer
	DB *pgxpool.Pool
}

func NewTMItemServerImpl(db *pgxpool.Pool) *TMItemServerImpl {
	return &TMItemServerImpl{
		DB: db,
	}
}

func (s *TMItemServerImpl) FindTmItemData(
	ctx context.Context,
	req *pb.TmItemQuery,
) (*pb.TMItemResponse, error) {

	rows, err := s.DB.Query(
		ctx,
		`SELECT uuid, name, price, status, created_at, updated_at, deleted_at
		 FROM tm_item
		 WHERE deleted_at IS NULL`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*pb.TMItemData

	for rows.Next() {
		var item domain.TMItem

		err := rows.Scan(
			&item.UUID,
			&item.Name,
			&item.Price,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.DeletedAt,
		)
		if err != nil {
			log.Println("SCAN ERROR:", err)
			continue
		}

		items = append(items, ToProtoItem(item))
	}

	return &pb.TMItemResponse{
		Status:  200,
		Error:   false,
		Message: "Success",
		Data:    items,
	}, nil
}

func (s *TMItemServerImpl) UpdateTmItemData(
	ctx context.Context,
	req *pb.TMItemUpdateRequest,
) (*pb.TMItemResponse, error) {

	const query = `
		UPDATE tm_item
		SET name = $2,
			price = $3,
			status = $4,
			updated_at = now()
		WHERE uuid = $1
		RETURNING uuid, name, price, status, created_at, updated_at, deleted_at
	`

	item := domain.TMItem{}
	err := s.DB.QueryRow(ctx, query,
		req.GetUuid(),
		req.GetName(),
		req.GetPrice(),
		req.GetStatus(),
	).Scan(
		&item.UUID,
		&item.Name,
		&item.Price,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	)

	if err != nil {
		return &pb.TMItemResponse{
			Status:  404,
			Error:   true,
			Message: "Item not found or update failed",
		}, nil
	}

	return &pb.TMItemResponse{
		Status:  200,
		Error:   false,
		Message: "Updated",
		Data:    []*pb.TMItemData{ToProtoItem(item)},
	}, nil
}

func (s *TMItemServerImpl) DeleteTmItemData(
	ctx context.Context,
	req *pb.TMItemDeleteRequest,
) (*pb.TMItemResponse, error) {

	const query = `
		UPDATE tm_item
		SET status = 0,
			deleted_at = NOW()
		WHERE uuid = $1
		RETURNING uuid, name, price, status, created_at, updated_at, deleted_at
	`

	item := domain.TMItem{}
	err := s.DB.QueryRow(ctx, query, req.GetUuid()).Scan(
		&item.UUID,
		&item.Name,
		&item.Price,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	)

	if err != nil {
		return &pb.TMItemResponse{
			Status:  404,
			Error:   true,
			Message: "Item not found",
			Data:    nil,
		}, nil
	}

	return &pb.TMItemResponse{
		Status:  200,
		Error:   false,
		Message: "Success!",
		Data:    []*pb.TMItemData{ToProtoItem(item)},
	}, nil
}

func (s *TMItemServerImpl) CreateTmItemData(
	ctx context.Context,
	req *pb.TMItemCreateRequest,
) (*pb.TMItemResponse, error) {

	const query = `
		INSERT INTO tm_item (uuid, name, price, status)
		VALUES (gen_random_uuid(), $1, $2, $3)
		RETURNING uuid, name, price, status, created_at, updated_at, deleted_at
	`

	item := domain.TMItem{}
	err := s.DB.QueryRow(ctx, query,
		req.GetName(),
		req.GetPrice(),
		req.GetStatus(),
	).Scan(
		&item.UUID,
		&item.Name,
		&item.Price,
		&item.Status,
		time.Now(),
		&item.UpdatedAt,
		&item.DeletedAt,
	)

	if err != nil {
		return &pb.TMItemResponse{
			Status:  500,
			Error:   true,
			Message: "Failed to create item: " + err.Error(),
			Data:    nil,
		}, nil
	}

	return &pb.TMItemResponse{
		Status:  201,
		Error:   false,
		Message: "Created",
		Data:    []*pb.TMItemData{ToProtoItem(item)},
	}, nil
}
