package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/narrahem/go-ecommerce-api/internal/service"
	"github.com/narrahem/go-ecommerce-api/pkg/response"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errMsg := err.Error()
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			var msgs []string
			for _, e := range valErrs {
				switch e.Tag() {
				case "required":
					msgs = append(msgs, fmt.Sprintf("%s is required", e.Field()))
				case "email":
					msgs = append(msgs, fmt.Sprintf("%s must be a valid email address", e.Field()))
				case "min":
					msgs = append(msgs, fmt.Sprintf("%s must be at least %s characters long", e.Field(), e.Param()))
				default:
					msgs = append(msgs, fmt.Sprintf("%s failed on %s", e.Field(), e.Tag()))
				}
			}
			errMsg = strings.Join(msgs, ", ")
		}

		response.Error(c, http.StatusBadRequest, errMsg)
		return
	}

	input := service.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

	user, err := h.authService.Register(c.Request.Context(), input)
	if err != nil {
		status := http.StatusInternalServerError
		errMsg := err.Error()

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			status = http.StatusBadRequest
			if strings.Contains(pgErr.ConstraintName, "users_email_key") {
				errMsg = "email is already registered"
			} else if strings.Contains(pgErr.ConstraintName, "users_phone_key") {
				errMsg = "phone number is already registered"
			} else {
				errMsg = "duplicate entry violates unique constraint"
			}
		} else if strings.Contains(errMsg, "duplicate key value") {
			status = http.StatusBadRequest
			if strings.Contains(errMsg, "users_email_key") {
				errMsg = "email is already registered"
			} else if strings.Contains(errMsg, "users_phone_key") {
				errMsg = "phone number is already registered"
			}
		} else if errMsg == "email is already registered" || errMsg == "phone number is already registered" || errMsg == "name, email, and password are required" {
			status = http.StatusBadRequest
		}

		response.Error(c, status, errMsg)
		return
	}

	response.Success(c, http.StatusCreated, "user registered successfully", user)
}
