package http

import (
	pb "table_link_be/api/grpc/gen/go/proto/tm_ingredient"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TMIngredientHandler struct {
	client pb.TmIngredientServiceClient
	db     *pgxpool.Pool
}

func NewTMIngredientHandler(client pb.TmIngredientServiceClient, db *pgxpool.Pool) *TMIngredientHandler {
	return &TMIngredientHandler{
		client: client,
		db:     db,
	}
}

func (h *TMIngredientHandler) GetIngredients(c *fiber.Ctx) error {
	uuid := c.Query("uuid")

	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	var uuidPtr *string
	if uuid != "" {
		uuidPtr = &uuid
	}

	page32 := int32(page)
	limit32 := int32(limit)

	resp, err := h.client.FindTmIngredient(
		c.Context(),
		&pb.TmIngredientQuery{
			Uuid:  uuidPtr,
			Page:  &page32,
			Limit: &limit32,
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *TMIngredientHandler) CreateIngredient(c *fiber.Ctx) error {
	var body struct {
		Name        string `json:"name"`
		CauseAlergy bool   `json:"cause_alergy"`
		Type        int32  `json:"type"`
		Status      int32  `json:"status"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.client.CreateTmIngredient(
		c.Context(),
		&pb.TmIngredientCreateRequest{
			Name:        body.Name,
			CauseAlergy: body.CauseAlergy,
			Type:        body.Type,
			Status:      body.Status,
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *TMIngredientHandler) UpdateIngredient(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	var body struct {
		Name        string `json:"name"`
		CauseElergy bool   `json:"cause_alergy"`
		Type        int32  `json:"type"`
		Status      int32  `json:"status"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.client.UpdateTmIngredient(
		c.Context(),
		&pb.TmIngredientUpdateRequest{
			Uuid:        uuid,
			Name:        body.Name,
			CauseAlergy: &body.CauseElergy,
			Type:        body.Type,
			Status:      body.Status,
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *TMIngredientHandler) DeleteIngredient(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	resp, err := h.client.DeleteTmIngredient(
		c.Context(),
		&pb.TmIngredientDeleteRequest{
			Uuid: uuid,
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}
