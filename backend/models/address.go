package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Address struct {
	bun.BaseModel `bun:"table:addresses,alias:a"`

	ID        uuid.UUID `bun:"id,pk,type:uuid,default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `bun:"user_id,notnull,type:uuid" json:"user_id"`
	City      string    `bun:"city,notnull" json:"city"`
	Country   string    `bun:"country,notnull" json:"country"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp" json:"created_at"`

	// Relations
	User *User `bun:"rel:belongs-to,join:user_id=id" json:"user,omitempty"`
}
