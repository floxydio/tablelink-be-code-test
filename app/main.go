package main

import (
	"log"
	"net"
	pbTmIngredient "table_link_be/api/grpc/gen/go/proto/tm_ingredient"
	pb "table_link_be/api/grpc/gen/go/proto/tm_item"
	pbTmItemIngredient "table_link_be/api/grpc/gen/go/proto/tm_item_ingredients"

	"table_link_be/internal/adapter/grpcserver"
	"table_link_be/internal/adapter/http"
	"table_link_be/internal/infrastructure/db"
	grpcClient "table_link_be/internal/infrastructure/grpc"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	errDotenv := godotenv.Load()

	if errDotenv != nil {
		log.Fatal("Error loading .env file")
	}

	// POOL DB
	pool, err := db.NewPgxPool()
	if err != nil {
		log.Fatalf("Database Not Connected!")
	}

	defer pool.Close()

	// gRPC
	grpcClients, errGrpc := grpcClient.NewGRPCClients("127.0.0.1:50051")
	if errGrpc != nil {
		log.Fatalf("gRPC cannot Connect: %v", errGrpc)
	}
	defer grpcClients.Close()

	go func() {
		lis, err := net.Listen("tcp", "127.0.0.1:50051")
		if err != nil {
			log.Fatalf("failed to listen grpc: %v", err)
		}

		grpcSrv := grpc.NewServer()

		pb.RegisterTMItemDataServiceServer(grpcSrv, grpcserver.NewTMItemServerImpl(pool))
		pbTmIngredient.RegisterTmIngredientServiceServer(grpcSrv, grpcserver.NewTMIngredientServerImpl(pool))
		pbTmItemIngredient.RegisterTMItemIngredientsServer(grpcSrv, grpcserver.NewTMItemIngredientsServerImpl(pool))
		log.Println("[gRPC] on 127.0.0.1:50051")

		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("grpc serve error: %v", err)
		}
	}()

	// Handler
	tmItemHandler := http.NewTMItemHTTPHandler(
		grpcClients.TMItem,
		pool,
	)
	ingredientHandler := http.NewTMIngredientHandler(grpcClients.TMItemIngredient, pool)
	ingRelationHandler := http.NewTMItemIngredientHandler(grpcClients.TMItemIngredients)

	// Fiber
	app := fiber.New()

	app.Get("/tm-item", tmItemHandler.GetItem)
	app.Post("/tm-item", tmItemHandler.CreateItem)
	app.Put("/tm-item/:uuid", tmItemHandler.UpdateItem)
	app.Delete("/tm-item/:uuid", tmItemHandler.DeleteItem)

	app.Get("/tm-ingredient", ingredientHandler.GetIngredients)
	app.Post("/tm-ingredient", ingredientHandler.CreateIngredient)
	app.Put("/tm-ingredient/:uuid", ingredientHandler.UpdateIngredient)
	app.Delete("/tm-ingredient/:uuid", ingredientHandler.DeleteIngredient)

	app.Delete("/tm-item-ingredient", ingRelationHandler.DeleteRelation)

	app.Listen(":3500")
}
