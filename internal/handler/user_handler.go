package handler

import (
	"encoding/json"
	"errors"
	"inventory-api/internal/dto/request"
	"inventory-api/internal/dto/response"
	"inventory-api/internal/model"
	"inventory-api/internal/service"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

type UserHandler struct {
  userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler{
	return &UserHandler{
		userService: userService,
	}
}

func (handler *UserHandler) CreateUser(
	writer http.ResponseWriter,
	Request *http.Request,
) {
	var userRequest request.CreateUserRequest

	err := json.NewDecoder(Request.Body).Decode(&userRequest)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	user := model.Users{
		Name: userRequest.Name,
		Email: userRequest.Email,
		Password: userRequest.Password,
	}

	err = handler.userService.CreateUser(
		Request.Context(),
		&user,
	)
	if err != nil {
		http.Error(writer, "Failed Create User", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message": "Success Create User",
		"data": response.ToUserResponse(&user),
	})

}

func (handler *UserHandler) UpdateUser(
	writer http.ResponseWriter, 
	request *http.Request,
) {
	var user model.Users

	userID, err := strconv.ParseUint(request.PathValue("id"),10, 64)
	if err != nil {
		http.Error(writer, "Invalid User ID", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(request.Body).Decode(&user)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	user.ID = userID

	err = handler.userService.UpdateUser(
		request.Context(),
		&user,
	)
	if err != nil{
		http.Error(writer, "Failed Update User", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Success Update User",
			"data": response.ToUserResponse(&user),
	})
}

func (handler *UserHandler) FindByIDUser(
	writer http.ResponseWriter, 
	request *http.Request,
) {

	userID, err := strconv.ParseUint(request.PathValue("id"),10, 64)
	if err != nil {
		http.Error(writer, "Invalid User ID", http.StatusBadRequest)
		return
	}
	
	user, err := handler.userService.FindByIDUser(
		request.Context(),
		userID,
	)
	if err != nil{
		if errors.Is(err, *&gorm.ErrRecordNotFound) {
			http.Error(writer, "User Not Found", http.StatusNotFound)
			return
		}
		http.Error(writer, "Invalid get user id", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Success Update User",
		"data": response.ToUserResponse(user),
	})
}

func (handler *UserHandler) FindByEmailUser(
	writer http.ResponseWriter, 
	request *http.Request,
) {
	email := request.URL.Query().Get("email")
	if email == "" {
		http.Error(writer,"Email is required",http.StatusBadRequest)
		return
	}

	user, err := handler.userService.FindByEmailUser(
		request.Context(),
		email,
	)
	if err != nil{
		if errors.Is(err, *&gorm.ErrRecordNotFound) {
			http.Error(writer, "User Not Found", http.StatusNotFound)
			return
		}
		http.Error(writer, "Invalid get user id", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "User retrieved successfully",
		"data": response.ToUserResponse(user),
	})
}
