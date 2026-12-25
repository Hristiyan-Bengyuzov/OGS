package dto

import "time"

type GuideAuthor struct {
	ID   uint   `json:"id" example:"2"`
	Name string `json:"name" example:"Jane D."`
} // @name GuideAuthor

type GuideSummaryResponse struct {
	ID              uint        `json:"id" example:"1"`
	GameID          uint        `json:"gameId" example:"1"`
	Title           string      `json:"title" example:"Every test chamber, step by step"`
	Category        string      `json:"category" enums:"walkthrough,basics,achievements,characters,maps,secrets,multiplayer,technical,other" example:"walkthrough"`
	Author          GuideAuthor `json:"author"`
	ViewCount       int         `json:"viewCount" example:"128"`
	HelpfulVotes    int64       `json:"helpfulVotes" example:"12"`
	NotHelpfulVotes int64       `json:"notHelpfulVotes" example:"1"`
	CreatedAt       time.Time   `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt       time.Time   `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GuideSummaryResponse

type GuideResponse struct {
	GuideSummaryResponse
	Sections []SectionResponse `json:"sections"`
	MyVote   *bool             `json:"myVote" example:"true"`
} // @name GuideResponse

type SectionResponse struct {
	ID        uint            `json:"id" example:"1"`
	Position  int             `json:"position" example:"0"`
	Title     string          `json:"title" example:"Chapter 1: The Courtesy Call"`
	Body      string          `json:"body" example:"Wait for the **portal gun**, then place a portal on the white wall."`
	Images    []ImageResponse `json:"images"`
	CreatedAt time.Time       `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt time.Time       `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GuideSectionResponse

type ImageResponse struct {
	ID          uint      `json:"id" example:"1"`
	Position    int       `json:"position" example:"0"`
	URL         string    `json:"url" example:"http://localhost:9000/ogs-public/guides/1/9f1c2e7a4b5d6c8e0f1a2b3c4d5e6f70.png"`
	ContentType string    `json:"contentType" example:"image/png"`
	Size        int64     `json:"size" example:"245760"`
	CreatedAt   time.Time `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt   time.Time `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name GuideImageResponse

type GuideListResponse struct {
	Items  []GuideSummaryResponse `json:"items"`
	Total  int64                  `json:"total" example:"42"`
	Limit  int                    `json:"limit" example:"20"`
	Offset int                    `json:"offset" example:"0"`
} // @name GuideListResponse

type VotesResponse struct {
	GuideID         uint  `json:"guideId" example:"1"`
	HelpfulVotes    int64 `json:"helpfulVotes" example:"12"`
	NotHelpfulVotes int64 `json:"notHelpfulVotes" example:"1"`
	MyVote          *bool `json:"myVote" example:"true"`
} // @name GuideVotesResponse

type VideoLinkResponse struct {
	URL string `json:"url" example:"https://www.facebook.com/reel/917525744151644/"`
} // @name VideoLinkResponse
