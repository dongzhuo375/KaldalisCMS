package core

import (
	"KaldalisCMS/internal/core/entity"
	"context"
)

// PostService describes the article publishing use cases exposed to delivery layers.
// Public and management concerns are split explicitly so HTTP handlers do not need to infer
// visibility rules from route naming alone.
type PostService interface {
	ListPublicPosts(ctx context.Context) ([]entity.Post, error)
	GetPublicPostByID(ctx context.Context, id uint) (entity.Post, error)

	ListAdminPosts(ctx context.Context, actorUserID uint, actorRole string) ([]entity.Post, error)
	GetAdminPostByID(ctx context.Context, id uint, actorUserID uint, actorRole string) (entity.Post, error)
	CreateAdminPost(ctx context.Context, actorUserID uint, actorRole string, post entity.Post) (entity.Post, error)
	UpdateAdminPost(ctx context.Context, id uint, patch entity.PostPatch, actorUserID uint, actorRole string) error
	DeleteAdminPost(ctx context.Context, id uint, actorUserID uint, actorRole string) error
	PublishAdminPost(ctx context.Context, id uint, actorUserID uint, actorRole string) error
	MovePostToDraft(ctx context.Context, id uint, actorUserID uint, actorRole string) error
}

type UserService interface {
	CreateUser(ctx context.Context, user entity.User) error
	VerifyUser(ctx context.Context, username, password string) (entity.User, error)
	Login(ctx context.Context, username, password string) (entity.User, error)
	GetUserByID(ctx context.Context, id uint) (entity.User, error)
	Logout()
	//后面估计还加
}

// TagService defines tag-related business operations.
type TagService interface {
	Create(ctx context.Context, tag entity.Tag) (entity.Tag, error)
	GetAll(ctx context.Context) ([]entity.Tag, error)
	GetByID(ctx context.Context, id uint) (entity.Tag, error)
	GetByName(ctx context.Context, name string) (entity.Tag, error)
	Update(ctx context.Context, tag entity.Tag) (entity.Tag, error)
	Delete(ctx context.Context, id uint) error
}

// CategoryService defines category-related business operations.
type CategoryService interface {
	Create(ctx context.Context, category entity.Category) (entity.Category, error)
	GetAll(ctx context.Context) ([]entity.Category, error)
	GetByID(ctx context.Context, id uint) (entity.Category, error)
	GetByName(ctx context.Context, name string) (entity.Category, error)
	Update(ctx context.Context, category entity.Category) (entity.Category, error)
	Delete(ctx context.Context, id uint) error
}

// AuditService defines the methods for logging audit events.
type AuditService interface {
	// RecordActionTx records an audit event within an existing transaction.
	RecordActionTx(ctx context.Context, tx any, action string, resourceType string, resourceID string, result string, riskLevel entity.RiskLevel, meta map[string]any) error

	// RecordAction is for direct recording without an existing transaction wrapper (usually not recommended,
	// unless standalone). Falls back to standard Tx.
	RecordAction(ctx context.Context, action string, resourceType string, resourceID string, result string, riskLevel entity.RiskLevel, meta map[string]any) error
}
