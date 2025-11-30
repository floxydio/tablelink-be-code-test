package grpcserver

import (
	"context"
	"log"
	pb "table_link_be/api/grpc/gen/go/proto/tm_item_ingredients"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TMItemIngredientsServerImpl struct {
	pb.UnimplementedTMItemIngredientsServer
	DB *pgxpool.Pool
}

func NewTMItemIngredientsServerImpl(db *pgxpool.Pool) *TMItemIngredientsServerImpl {
	return &TMItemIngredientsServerImpl{DB: db}
}

func (s *TMItemIngredientsServerImpl) DeleteTmItemIngredient(
	ctx context.Context,
	req *pb.TmItemIngredientDeleteRequest,
) (*pb.TMItemingredientResponse, error) {

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return &pb.TMItemingredientResponse{
			Status:  500,
			Error:   true,
			Message: "Failed to start transaction",
		}, nil
	}
	defer tx.Rollback(ctx)

	const qDeleteRel = `
		DELETE FROM tm_item_ingredient
		WHERE uuid_item = $1 AND uuid_ingredient = $2
		RETURNING uuid_item, uuid_ingredient
	`

	var deleted pb.TmItemIngredientsData

	err = tx.QueryRow(ctx, qDeleteRel,
		req.GetUuidItem(),
		req.GetUuidIngredient(),
	).Scan(
		&deleted.UuidItem,
		&deleted.UuidIngredient,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return &pb.TMItemingredientResponse{
				Status:  404,
				Error:   true,
				Message: "Relation not found",
			}, nil
		}

		log.Println("DELETE RELATION ERROR:", err)
		return &pb.TMItemingredientResponse{
			Status:  500,
			Error:   true,
			Message: "Failed to delete relation",
		}, nil
	}

	const qSoftDelete = `
		UPDATE tm_ingredient
		SET status = 0,
		    deleted_at = NOW()
		WHERE uuid = $1
		RETURNING uuid
	`

	var ingUUID string
	err = tx.QueryRow(ctx, qSoftDelete, req.GetUuidIngredient()).Scan(&ingUUID)

	if err != nil {
		log.Println("SOFT DELETE ERROR:", err)
		return &pb.TMItemingredientResponse{
			Status:  500,
			Error:   true,
			Message: "Failed to delete ingredient",
		}, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return &pb.TMItemingredientResponse{
			Status:  500,
			Error:   true,
			Message: "Transaction commit failed",
		}, nil
	}

	return &pb.TMItemingredientResponse{
		Status:  200,
		Error:   false,
		Message: "Relation and Ingredient deleted",
		Data:    []*pb.TmItemIngredientsData{&deleted},
	}, nil
}
