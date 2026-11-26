package auction

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func connectTestDatabase(t *testing.T) *mongo.Database {
	mongoURL := os.Getenv("MONGODB_URL")
	if mongoURL == "" {
		mongoURL = "mongodb://admin:admin@127.0.0.1:27017/?authSource=admin"
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().
		ApplyURI(mongoURL).
		SetServerSelectionTimeout(time.Second*5))
	if err != nil {
		t.Skipf("MongoDB indisponível: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		t.Skipf("MongoDB indisponível: %v", err)
	}

	database := client.Database("auctions_test")

	t.Cleanup(func() {
		database.Drop(context.Background())
		client.Disconnect(context.Background())
	})

	return database
}

func TestCreateAuction_ShouldCloseAuctionAfterDuration(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "2s")
	ctx := context.Background()

	auctionRepository := NewAuctionRepository(connectTestDatabase(t))
	assert.Equal(t, time.Second*2, auctionRepository.auctionDuration)

	auctionEntity, err := auction_entity.CreateAuction(
		"Notebook", "Eletrônicos", "Notebook usado em ótimo estado", auction_entity.Used)
	assert.Nil(t, err)

	err = auctionRepository.CreateAuction(ctx, auctionEntity)
	assert.Nil(t, err)

	auctionFound, err := auctionRepository.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, err)
	assert.Equal(t, auction_entity.Active, auctionFound.Status)

	time.Sleep(auctionRepository.auctionDuration + time.Second)

	auctionFound, err = auctionRepository.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, err)
	assert.Equal(t, auction_entity.Completed, auctionFound.Status)
}

func TestGetAuctionDuration_ShouldUseDefaultWhenEnvIsInvalid(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "valor_invalido")
	assert.Equal(t, time.Minute*5, getAuctionDuration())

	t.Setenv("AUCTION_DURATION", "45s")
	assert.Equal(t, time.Second*45, getAuctionDuration())
}
