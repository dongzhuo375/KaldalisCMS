package entity

// Category represents a post category.
//
// Note: database-specific mapping is intentionally omitted for now.
type Category struct {
	ID   uint
	Name string
	Slug string
}
