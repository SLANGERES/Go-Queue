package schema

type CreateQueueSchema struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
}