package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OAuthProvider struct {
	ProviderName string    `bson:"provider_name" json:"provider_name"` // e.g., "google", "github"
	ProviderID   string    `bson:"provider_id" json:"provider_id"`     // e.g., Google user ID
	AccessToken  string    `bson:"access_token,omitempty" json:"access_token,omitempty"`
	RefreshToken string    `bson:"refresh_token,omitempty" json:"refresh_token,omitempty"`
	LinkedAt     time.Time `bson:"linked_at" json:"linked_at"`
}

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"password_hash,omitempty" json:"-"` // hide in JSON
	DisplayName  string             `bson:"display_name" json:"display_name"`
	AvatarURL    string             `bson:"avatar_url,omitempty" json:"avatar_url,omitempty"`
	Status       string             `bson:"status,omitempty" json:"status,omitempty"`

	Providers []OAuthProvider `bson:"providers,omitempty" json:"providers,omitempty"`

	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
	LastLoginAt time.Time `bson:"last_login_at,omitempty" json:"last_login_at,omitempty"`
}
