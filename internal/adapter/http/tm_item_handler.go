package http

import (
	pb "table_link_be/api/grpc/gen/go/proto/tm_item"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TmItemHandler struct {
	client pb.TMItemDataServiceClient
	db     *pgxpool.Pool
}

func NewTMItemHTTPHandler(client pb.TMItemDataServiceClient, db *pgxpool.Pool) *TmItemHandler {
	return &TmItemHandler{client: client, db: db}
}

func (h *TmItemHandler) GetItem(c *fiber.Ctx) error {
	uuid := c.Query("uuid")
	resp, err := h.client.FindTmItemData(c.Context(), &pb.TmItemQuery{
		Uuid: &uuid,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(resp)
}

func (h *TmItemHandler) CreateItem(c *fiber.Ctx) error {
	var body struct {
		Name   string  `json:"name"`
		Price  float32 `json:"price"`
		Status int32   `json:"status"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.client.CreateTmItemData(
		c.Context(),
		&pb.TMItemCreateRequest{
			Name:   body.Name,
			Price:  body.Price,
			Status: body.Status,
		},
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *TmItemHandler) UpdateItem(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	var body struct {
		Name   string  `json:"name"`
		Price  float32 `json:"price"`
		Status int32   `json:"status"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.client.UpdateTmItemData(
		c.Context(),
		&pb.TMItemUpdateRequest{
			Uuid:   uuid,
			Name:   body.Name,
			Price:  body.Price,
			Status: body.Status,
		},
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *TmItemHandler) DeleteItem(c *fiber.Ctx) error {
	uuid := c.Params("uuid")

	resp, err := h.client.DeleteTmItemData(
		c.Context(),
		&pb.TMItemDeleteRequest{
			Uuid: uuid,
		},
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}
