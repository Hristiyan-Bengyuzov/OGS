package user

import (
	"ogs/internal/platform/auth"
	"ogs/internal/platform/crud"
	"ogs/internal/user/dto"
)

func toResponse(u *User) dto.UserResponse {
	return dto.UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Role:      string(u.Role),
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func toListResponse(page crud.Page[User], opts crud.ListOptions) dto.UserListResponse {
	items := make([]dto.UserResponse, len(page.Items))
	for i := range page.Items {
		items[i] = toResponse(&page.Items[i])
	}
	return dto.UserListResponse{
		Items:  items,
		Total:  page.Total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
}

func toLoginResponse(u *User, token auth.Token) dto.LoginResponse {
	return dto.LoginResponse{
		AccessToken: token.Value,
		TokenType:   "Bearer",
		ExpiresAt:   token.ExpiresAt,
		User:        toResponse(u),
	}
}
