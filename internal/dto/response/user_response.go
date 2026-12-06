package response

import (
	"inventory-api/internal/model"
	"time"
)

type UserResponse struct {
	ID        uint64 `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

func ToUserResponse(user *model.Users) UserResponse {
	return UserResponse{
		ID: user.ID,
		Name: user.Name,
		Email: user.Email,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}