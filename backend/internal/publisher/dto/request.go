package dto

type CreatePublisherRequest struct {
	Name        string `json:"name" validate:"required,max=150" example:"Valve"`
	Description string `json:"description" example:"Developer of Half-Life and Portal"`
	Website     string `json:"website" validate:"omitempty,http_url,max=255" example:"https://www.valvesoftware.com"`
	LogoURL     string `json:"logoUrl" validate:"omitempty,http_url,max=255" example:"https://example.com/valve.png"`
} // @name CreatePublisherRequest

type UpdatePublisherRequest struct {
	Name        string `json:"name" validate:"required,max=150" example:"Valve Corporation"`
	Description string `json:"description" example:"Developer of Half-Life and Portal"`
	Website     string `json:"website" validate:"omitempty,http_url,max=255" example:"https://www.valvesoftware.com"`
	LogoURL     string `json:"logoUrl" validate:"omitempty,http_url,max=255" example:"https://example.com/valve.png"`
} // @name UpdatePublisherRequest
