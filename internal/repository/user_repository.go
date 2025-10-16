package repository

import (
	"context"
	"log"
	"time"

	"github.com/aatapu/orderbill_backend/internal/config"
	"github.com/aatapu/orderbill_backend/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database, cfg *config.Config) *UserRepository {
	return &UserRepository{
		collection: db.Collection(cfg.Mongo.UserCollection),
	}
}

func (r *UserRepository) Create(user *models.User) error {
	log.Printf("[Repository] Creating user with email: %s", user.Email)
	log.Printf("[Repository] Password hash length: %d", len(user.Password))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		log.Printf("[Repository] Error creating user: %v", err)
		return err
	}
	log.Printf("[Repository] Created user with ID: %v", result.InsertedID)

	return nil
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	log.Printf("[Repository] Finding user by email: %s", email)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("[Repository] User not found with email: %s", email)
			return nil, err
		}
		log.Printf("[Repository] Error finding user: %v", err)
		return nil, err
	}

	log.Printf("[Repository] Found user with email: %s", user.Email)
	log.Printf("[Repository] Retrieved hash length: %d", len(user.Password))

	return &user, nil
}
