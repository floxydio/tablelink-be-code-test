package grpcserver

import (
	"context"
	"log"
	"table_link_be/internal/domain"

	pb "table_link_be/api/grpc/gen/go/proto/tm_ingredient"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TMIngredientServerImpl struct {
	pb.UnimplementedTmIngredientServiceServer
	DB *pgxpool.Pool
}

func NewTMIngredientServerImpl(db *pgxpool.Pool) *TMIngredientServerImpl {
	return &TMIngredientServerImpl{DB: db}
}

func (s *TMIngredientServerImpl) FindTmIngredient(
	ctx context.Context,
	req *pb.TmIngredientQuery,
) (*pb.TMIngredientResponse, error) {

	if req.Uuid != nil && *req.Uuid != "" {
		return s.findById(ctx, *req.Uuid)
	}

	page := int32(1)
	limit := int32(10)

	if req.Page != nil && *req.Page > 0 {
		page = *req.Page
	}
	if req.Limit != nil && *req.Limit > 0 {
		limit = *req.Limit
	}

	offset := (page - 1) * limit

	return s.findPaginated(ctx, limit, offset)
}

func (s *TMIngredientServerImpl) findById(ctx context.Context, uuid string) (*pb.TMIngredientResponse, error) {

	const q = `
		SELECT uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at
		FROM tm_ingredient
		WHERE uuid = $1 AND deleted_at IS NULL
	`

	var ing domain.TMIngredient

	err := s.DB.QueryRow(ctx, q, uuid).Scan(
		&ing.UUID,
		&ing.Name,
		&ing.CauseAlergy,
		&ing.Type,
		&ing.Status,
		&ing.CreatedAt,
		&ing.UpdatedAt,
		&ing.DeletedAt,
	)

	if err != nil {
		return &pb.TMIngredientResponse{
			Status:  404,
			Error:   true,
			Message: "Ingredient not found",
			Data:    nil,
		}, nil
	}

	return &pb.TMIngredientResponse{
		Status:  200,
		Error:   false,
		Message: "Success",
		Data:    []*pb.TmIngredientData{toProtoIngredient(ing)},
	}, nil
}

func (s *TMIngredientServerImpl) findPaginated(ctx context.Context, limit, offset int32) (*pb.TMIngredientResponse, error) {

	// fmt.Println("limit", limit)
	// fmt.Println("offset", offset)

	const q = `
		SELECT uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at
		FROM tm_ingredient
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.DB.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*pb.TmIngredientData

	for rows.Next() {
		var ing domain.TMIngredient

		err := rows.Scan(
			&ing.UUID,
			&ing.Name,
			&ing.CauseAlergy,
			&ing.Type,
			&ing.Status,
			&ing.CreatedAt,
			&ing.UpdatedAt,
			&ing.DeletedAt,
		)

		if err != nil {
			log.Println("SCAN ERROR:", err)
			continue
		}

		list = append(list, toProtoIngredient(ing))
	}

	return &pb.TMIngredientResponse{
		Status:  200,
		Error:   false,
		Message: "Success",
		Data:    list,
	}, nil
}

func (s *TMIngredientServerImpl) CreateTmIngredient(
	ctx context.Context,
	req *pb.TmIngredientCreateRequest,
) (*pb.TMIngredientResponse, error) {

	const q = `
		INSERT INTO tm_ingredient (uuid, name, cause_alergy, type, status)
		VALUES (gen_random_uuid(), $1, $2, $3, $4)
		RETURNING uuid, name, cause_alergy, type, status
	`

	var ing domain.TMIngredient

	err := s.DB.QueryRow(ctx, q,
		req.GetName(),
		req.GetCauseAlergy(),
		req.GetType(),
		req.GetStatus(),
	).Scan(
		&ing.UUID,
		&ing.Name,
		&ing.CauseAlergy,
		&ing.Type,
		&ing.Status,
	)

	if err != nil {
		return &pb.TMIngredientResponse{
			Status:  500,
			Error:   true,
			Message: "Create failed: " + err.Error(),
			Data:    nil,
		}, nil
	}

	return &pb.TMIngredientResponse{
		Status:  201,
		Error:   false,
		Message: "Created",
		Data:    []*pb.TmIngredientData{toProtoIngredient(ing)},
	}, nil
}

func (s *TMIngredientServerImpl) UpdateTmIngredient(
	ctx context.Context,
	req *pb.TmIngredientUpdateRequest,
) (*pb.TMIngredientResponse, error) {

	const q = `
		UPDATE tm_ingredient
		SET name = $2,
			cause_alergy = $3,
			type = $4,
			status = $5,
			updated_at = NOW()
		WHERE uuid = $1
		RETURNING uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at
	`

	var ing domain.TMIngredient

	err := s.DB.QueryRow(ctx, q,
		req.GetUuid(),
		req.GetName(),
		req.GetCauseAlergy(),
		req.GetType(),
		req.GetStatus(),
	).Scan(
		&ing.UUID,
		&ing.Name,
		&ing.CauseAlergy,
		&ing.Type,
		&ing.Status,
		&ing.CreatedAt,
		&ing.UpdatedAt,
		&ing.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return &pb.TMIngredientResponse{
				Status:  404,
				Error:   true,
				Message: "Ingredient not found",
			}, nil
		}

		return &pb.TMIngredientResponse{
			Status:  500,
			Error:   true,
			Message: "Update failed: " + err.Error(),
		}, nil
	}

	return &pb.TMIngredientResponse{
		Status:  200,
		Error:   false,
		Message: "Updated",
		Data:    []*pb.TmIngredientData{toProtoIngredient(ing)},
	}, nil
}

func (s *TMIngredientServerImpl) DeleteTmIngredient(
	ctx context.Context,
	req *pb.TmIngredientDeleteRequest,
) (*pb.TMIngredientResponse, error) {

	const q = `
		UPDATE tm_ingredient
		SET status = 0,
			deleted_at = NOW()
		WHERE uuid = $1
		RETURNING uuid, name, cause_alergy, type, status, created_at, updated_at, deleted_at
	`

	var ing domain.TMIngredient

	err := s.DB.QueryRow(ctx, q, req.GetUuid()).Scan(
		&ing.UUID,
		&ing.Name,
		&ing.CauseAlergy,
		&ing.Type,
		&ing.Status,
		&ing.CreatedAt,
		&ing.UpdatedAt,
		&ing.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return &pb.TMIngredientResponse{
				Status:  404,
				Error:   true,
				Message: "Ingredient not found",
			}, nil
		}

		return &pb.TMIngredientResponse{
			Status:  500,
			Error:   true,
			Message: "Delete failed: " + err.Error(),
		}, nil
	}

	return &pb.TMIngredientResponse{
		Status:  200,
		Error:   false,
		Message: "Deleted",
		Data:    []*pb.TmIngredientData{toProtoIngredient(ing)},
	}, nil
}

func toProtoIngredient(d domain.TMIngredient) *pb.TmIngredientData {
	cause := d.CauseAlergy
	return &pb.TmIngredientData{
		Uuid:        d.UUID,
		Name:        d.Name,
		CauseAlergy: &cause,
		Type:        d.Type,
		Status:      d.Status,
	}
}
