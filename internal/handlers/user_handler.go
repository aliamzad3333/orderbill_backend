package handlers

import (
	"log"
	"net/http"
	"strings"

	"github.com/aatapu/orderbill_backend/internal/models"
	"github.com/aatapu/orderbill_backend/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[Handler] Register JSON binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Trim whitespace from inputs
	req.Email = strings.TrimSpace(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	req.Password = strings.TrimSpace(req.Password)

	log.Printf("[Handler] Register request received - Email: %s, Password length: %d", req.Email, len(req.Password))

	user, err := h.userService.Register(&req)
	if err != nil {
		if err.Error() == "email already registered" {
			log.Printf("[Handler] Register failed: email already exists - %s", req.Email)
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		log.Printf("[Handler] Register failed with error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("[Handler] Register successful for user: %s", user.Email)
	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

func (h *UserHandler) Login(c *gin.Context) {
	log.Printf("[Handler] Received login request")

	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[Handler] Login request binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Trim whitespace from inputs
	req.Email = strings.TrimSpace(req.Email)
	req.Password = strings.TrimSpace(req.Password)

	log.Printf("[Handler] Login request parsed - Email: %s", req.Email)
	log.Printf("[Handler] Password bytes: %v", []byte(req.Password))
	log.Printf("[Handler] Password hex: %x", []byte(req.Password))

	response, err := h.userService.Login(&req)
	if err != nil {
		log.Printf("[Handler] Login failed for email %s: %v", req.Email, err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	log.Printf("[Handler] Login successful for user: %s", req.Email)
	c.JSON(http.StatusOK, gin.H{"token": response.Token})
}

type TestHashRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) TestHash(c *gin.Context) {
	var req TestHashRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.userService.TestStoredHash(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Hash test successful"})
}

func (h *UserHandler) Logout(c *gin.Context) {
	// Since we're using JWT, we don't need to do anything server-side
	// The client should remove the token from their storage
	c.JSON(http.StatusOK, gin.H{
		"message": "Successfully logged out",
	})
}
