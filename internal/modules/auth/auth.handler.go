package auth

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	response "github.com/jhonny-berdeja/calistenia-api/internal/common/helpers"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/dto"
)

type service interface {
	Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error)
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (dto.UserResponse, error)
	GetUserByID(ctx context.Context, id int64) (dto.UserResponse, error)
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

// Login godoc
// @Summary      Log in
// @Description  Checks the credentials and returns an access token (valid 24 hours) with the user data.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Credentials"
// @Success      200   {object}  response.Response{data=dto.LoginResponse}
// @Failure      400   {object}  response.Response  "Invalid JSON or missing fields"
// @Failure      401   {object}  response.Response  "Unknown email or wrong password"
// @Failure      500   {object}  response.Response
// @Router       /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	result, loginErr := h.svc.Login(r.Context(), req)
	switch {
	case errors.Is(loginErr, ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, loginErr.Error())
	case loginErr != nil:
		log.Printf("login: %v", loginErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	default:
		response.JSON(w, http.StatusOK, "login successful", result)
	}
}

// GetUserByID godoc
// @Summary      Get a user by id
// @Tags         auth
// @Produce      json
// @Param        id   path      int  true  "User id"  minimum(1)
// @Success      200  {object}  response.Response{data=dto.UserResponse}
// @Failure      400  {object}  response.Response  "Invalid user id"
// @Failure      404  {object}  response.Response  "User not found"
// @Failure      500  {object}  response.Response
// @Router       /auth/users/{id} [get]
func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if parseErr != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, getErr := h.svc.GetUserByID(r.Context(), id)
	switch {
	case errors.Is(getErr, ErrUserNotFound):
		response.Error(w, http.StatusNotFound, getErr.Error())
	case getErr != nil:
		log.Printf("get user by id: %v", getErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	default:
		response.JSON(w, http.StatusOK, "user found", user)
	}
}

// CreateUser godoc
// @Summary      Register a new user
// @Description  Creates a user with the STUDENT role. Email and phone must be unique.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateUserRequest  true  "User data"
// @Success      201   {object}  response.Response{data=dto.UserResponse}
// @Failure      400   {object}  response.Response  "Invalid JSON or missing fields"
// @Failure      409   {object}  response.Response  "Email or phone already registered"
// @Failure      500   {object}  response.Response
// @Router       /auth/users [post]
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	created, createErr := h.svc.CreateUser(r.Context(), req)
	switch {
	case errors.Is(createErr, ErrEmailTaken), errors.Is(createErr, ErrPhoneTaken):
		response.Error(w, http.StatusConflict, createErr.Error())
	case createErr != nil:
		log.Printf("create user: %v", createErr)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	default:
		response.JSON(w, http.StatusCreated, "user created", created)
	}
}
