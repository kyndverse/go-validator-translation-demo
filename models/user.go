package models

// User represents a user with validation requirements
// Used for both CLI validation and web form processing
type User struct {
	Name  string `json:"name"  validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age"   validate:"gte=17,lte=60"`
}