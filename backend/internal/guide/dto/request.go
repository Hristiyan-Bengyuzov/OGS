package dto

type GuideFields struct {
	Title    string `json:"title" validate:"required,max=150" example:"Every test chamber, step by step"`
	Category string `json:"category" validate:"required,oneof=walkthrough basics achievements characters maps secrets multiplayer technical other" example:"walkthrough"`
} // @name GuideFields

type CreateGuideRequest struct {
	GuideFields
} // @name CreateGuideRequest

type UpdateGuideRequest struct {
	GuideFields
} // @name UpdateGuideRequest

type GuideFilter struct {
	Category string `query:"category" validate:"omitempty,oneof=walkthrough basics achievements characters maps secrets multiplayer technical other"`
}

type VideoLinkQuery struct {
	URL string `query:"url" validate:"required,max=500"`
}

type CreateSectionRequest struct {
	Title    string `json:"title" validate:"required,max=150" example:"Chapter 1: The Courtesy Call"`
	Body     string `json:"body" validate:"max=50000" trim:"false" example:"Wait for the **portal gun**, then place a portal on the white wall."`
	Position *int   `json:"position" validate:"omitempty,min=0" example:"0"`
} // @name CreateSectionRequest

type UpdateSectionRequest struct {
	Title    string `json:"title" validate:"required,max=150" example:"Chapter 1: The Courtesy Call"`
	Body     string `json:"body" validate:"max=50000" trim:"false" example:"Wait for the **portal gun**, then place a portal on the white wall."`
	Position *int   `json:"position" validate:"required,min=0" example:"0"`
} // @name UpdateSectionRequest

type MoveImageRequest struct {
	Position *int `json:"position" validate:"required,min=0" example:"1"`
} // @name MoveImageRequest

type VoteRequest struct {
	Helpful *bool `json:"helpful" validate:"required" example:"true"`
} // @name VoteRequest
