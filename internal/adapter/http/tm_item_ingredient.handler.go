package http

import (
	pb "table_link_be/api/grpc/gen/go/proto/tm_item_ingredients"

	"github.com/gofiber/fiber/v2"
)

type TMItemIngredientHandler struct {
	client pb.TMItemIngredientsClient
}

func NewTMItemIngredientHandler(client pb.TMItemIngredientsClient) *TMItemIngredientHandler {
	return &TMItemIngredientHandler{client: client}
}

func (h *TMItemIngredientHandler) DeleteRelation(c *fiber.Ctx) error {
	var body struct {
		UuidItem       string `json:"uuid_item"`
		UuidIngredient string `json:"uuid_ingredient"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	resp, err := h.client.DeleteTmItemIngredient(
		c.Context(),
		&pb.TmItemIngredientDeleteRequest{
			UuidItem:       body.UuidItem,
			UuidIngredient: body.UuidIngredient,
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}
