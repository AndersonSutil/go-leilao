package auction_test

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/infra/database/auction"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os"
	"testing"
	"time"
)

func TestAuctionClosure(t *testing.T) {
	os.Setenv("AUCTION_DURATION", "2s")
	ctx := context.Background()
	mongoURI := os.Getenv("MONGODB_URL")
	if mongoURI == "" {
		mongoURI = "mongodb://admin:admin@localhost:27017/auctions?authSource=admin"
	}

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		t.Fatal(err)
	}
	err = client.Ping(ctx, nil)
	if err != nil {
		t.Fatalf("Could not ping MongoDB: %v", err)
	}
	database := client.Database("auctions_test")
	repo := auction.NewAuctionRepository(database)

	auctionEntity, _ := auction_entity.CreateAuction("Test Product", "Category", "Description of product", auction_entity.New)

	errRepo := repo.CreateAuction(ctx, auctionEntity)
	if errRepo != nil {
		t.Fatalf("Error trying to insert auction: %v", errRepo)
	}

	// Check if created as Active
	createdAuction, errRepo := repo.FindAuctionById(ctx, auctionEntity.Id)
	if errRepo != nil {
		t.Fatal(errRepo)
	}
	if createdAuction.Status != auction_entity.Active {
		t.Errorf("Expected status Active, got %v", createdAuction.Status)
	}

	// Wait for duration + some margin
	time.Sleep(3 * time.Second)

	// Check if closed
	closedAuction, errRepo := repo.FindAuctionById(ctx, auctionEntity.Id)
	if errRepo != nil {
		t.Fatal(errRepo)
	}
	if closedAuction.Status != auction_entity.Completed {
		t.Errorf("Expected status Completed, got %v", closedAuction.Status)
	}

	database.Drop(ctx)
}
