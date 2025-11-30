package grpc

import (
	tmitemingredientpb "table_link_be/api/grpc/gen/go/proto/tm_ingredient"
	tmitempb "table_link_be/api/grpc/gen/go/proto/tm_item"
	tmitemingredientspb "table_link_be/api/grpc/gen/go/proto/tm_item_ingredients"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClients struct {
	TMItem            tmitempb.TMItemDataServiceClient
	TMItemIngredient  tmitemingredientpb.TmIngredientServiceClient
	TMItemIngredients tmitemingredientspb.TMItemIngredientsClient
	conn              *grpc.ClientConn
}

func NewGRPCClients(address string) (*GRPCClients, error) {
	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		return nil, err
	}

	return &GRPCClients{
		conn:              connection,
		TMItem:            tmitempb.NewTMItemDataServiceClient(connection),
		TMItemIngredient:  tmitemingredientpb.NewTmIngredientServiceClient(connection),
		TMItemIngredients: tmitemingredientspb.NewTMItemIngredientsClient(connection),
	}, nil
}

func (c *GRPCClients) Close() error {
	return c.conn.Close()
}
