package dto

type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email,max=255" example:"jane.doe@example.com"`
	Password  string `json:"password" validate:"required,min=8,max=72" trim:"false" example:"correct-horse-battery"`
	FirstName string `json:"firstName" validate:"required,max=100" example:"Jane"`
	LastName  string `json:"lastName" validate:"required,max=100" example:"Doe"`
} // @name RegisterRequest

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=255" example:"jane.doe@example.com"`
	Password string `json:"password" validate:"required,max=72" trim:"false" example:"correct-horse-battery"`
} // @name LoginRequest

type CreateUserRequest struct {
	Email     string `json:"email" validate:"required,email,max=255" example:"john.smith@example.com"`
	Password  string `json:"password" validate:"required,min=8,max=72" trim:"false" example:"correct-horse-battery"`
	FirstName string `json:"firstName" validate:"required,max=100" example:"John"`
	LastName  string `json:"lastName" validate:"required,max=100" example:"Smith"`
	Role      string `json:"role" validate:"required,oneof=customer administrator" example:"administrator"`
} // @name CreateUserRequest

type UpdateUserRequest struct {
	Email     string `json:"email" validate:"required,email,max=255" example:"jane.doe@example.com"`
	Password  string `json:"password" validate:"omitempty,min=8,max=72" trim:"false" example:"new-correct-horse-battery"`
	FirstName string `json:"firstName" validate:"required,max=100" example:"Jane"`
	LastName  string `json:"lastName" validate:"required,max=100" example:"Doe-Smith"`
	Role      string `json:"role" validate:"omitempty,oneof=customer administrator" example:"customer"`
} // @name UpdateUserRequest

type UserFilter struct {
	Email     string `query:"email" validate:"max=255"`
	FirstName string `query:"firstName" validate:"max=100"`
	LastName  string `query:"lastName" validate:"max=100"`
	Role      string `query:"role" validate:"omitempty,oneof=customer administrator"`
}
