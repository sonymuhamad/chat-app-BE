package migrations

import (
	"context"

	migrate "github.com/xakep666/mongo-migrate"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// up creates the users collection and unique index on email
func up(ctx context.Context, db *mongo.Database) error {
	// Up: create collection if not exists and ensure unique index on email
	if err := db.CreateCollection(ctx, "users"); err != nil {
		// CreateCollection returns an error if exists; we can proceed to ensure index
		// but mongo returns NamespaceExists; it's okay to continue
	}

	// Create unique index on email
	_, err := db.Collection("users").Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	)
	return err
}

// down drops the users collection
func down(ctx context.Context, db *mongo.Database) error {
	// Down: drop users collection
	return db.Collection("users").Drop(ctx)
}

// The init function registers the migration which creates the `users` collection
// and an index on email. The down migration drops the collection.
func init() {
	migrate.Register(up, down)
}
