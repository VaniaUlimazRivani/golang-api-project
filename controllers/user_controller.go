package controllers

import (
	"log"
	"net/http"
	"strconv"

	"golang-api-project/models"
	"golang-api-project/services"
	"golang-api-project/utils"
	"github.com/gin-gonic/gin"
)

// UserController handles user-related requests
type UserController struct {
	service services.UserService
}

// NewUserController creates a new user controller
func NewUserController(service services.UserService) *UserController {
	return &UserController{service: service}
}

// Register handles user registration
// @Summary Register a new user
// @Description Create a new user account
// @Accept json
// @Produce json
// @Param user body models.RegisterRequest true "User registration data"
// @Success 201 {object} utils.Response{data=models.User}
// @Failure 400 {object} utils.Response
// @Router /api/users/register [post]
func (uc *UserController) Register(c *gin.Context) {
	var req models.RegisterRequest

	// Bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Validation error: %v", err)
		utils.BadRequestResponse(c, err.Error())
		return
	}

	// Call service
	user, err := uc.service.Register(&req)
	if err != nil {
		log.Printf("Registration error: %v", err)
		utils.ConflictResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", user)
}

// Login handles user login
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Accept json
// @Produce json
// @Param user body models.LoginRequest true "User login data"
// @Success 200 {object} utils.Response{data=models.LoginResponse}
// @Failure 401 {object} utils.Response
// @Router /api/users/login [post]
func (uc *UserController) Login(c *gin.Context) {
	var req models.LoginRequest

	// Bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Validation error: %v", err)
		utils.BadRequestResponse(c, err.Error())
		return
	}

	// Call service
	response, err := uc.service.Login(&req)
	if err != nil {
		log.Printf("Login error: %v", err)
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

// GetAll retrieves all users
// @Summary Get all users
// @Description Retrieve list of all users
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.Response{data=[]models.User}
// @Failure 500 {object} utils.Response
// @Router /api/users [get]
func (uc *UserController) GetAll(c *gin.Context) {
	users, err := uc.service.GetAll()
	if err != nil {
		log.Printf("Get all users error: %v", err)
		utils.InternalServerErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", users)
}

// GetByID retrieves a user by ID
// @Summary Get user by ID
// @Description Retrieve a specific user by ID
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "User ID"
// @Success 200 {object} utils.Response{data=models.User}
// @Failure 404 {object} utils.Response
// @Router /api/users/{id} [get]
func (uc *UserController) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		log.Printf("Invalid user ID: %v", err)
		utils.BadRequestResponse(c, "Invalid user ID")
		return
	}

	user, err := uc.service.GetByID(uint(id))
	if err != nil {
		log.Printf("Get user by ID error: %v", err)
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}

// Update updates a user
// @Summary Update user
// @Description Update user information
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "User ID"
// @Param user body models.UpdateUserRequest true "User update data"
// @Success 200 {object} utils.Response{data=models.User}
// @Failure 400 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /api/users/{id} [put]
func (uc *UserController) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		log.Printf("Invalid user ID: %v", err)
		utils.BadRequestResponse(c, "Invalid user ID")
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Validation error: %v", err)
		utils.BadRequestResponse(c, err.Error())
		return
	}

	user, err := uc.service.Update(uint(id), &req)
	if err != nil {
		log.Printf("Update user error: %v", err)
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", user)
}

// Delete deletes a user
// @Summary Delete user
// @Description Delete a user by ID
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "User ID"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /api/users/{id} [delete]
func (uc *UserController) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		log.Printf("Invalid user ID: %v", err)
		utils.BadRequestResponse(c, "Invalid user ID")
		return
	}

	err = uc.service.Delete(uint(id))
	if err != nil {
		log.Printf("Delete user error: %v", err)
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}

// ChangePassword changes user password
// @Summary Change password
// @Description Change user password
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "User ID"
// @Param password body models.ChangePasswordRequest true "Password change data"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /api/users/{id}/change-password [post]
func (uc *UserController) ChangePassword(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		log.Printf("Invalid user ID: %v", err)
		utils.BadRequestResponse(c, "Invalid user ID")
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Validation error: %v", err)
		utils.BadRequestResponse(c, err.Error())
		return
	}

	err = uc.service.ChangePassword(uint(id), &req)
	if err != nil {
		log.Printf("Change password error: %v", err)
		if err.Error() == "invalid old password" {
			utils.UnauthorizedResponse(c, err.Error())
		} else {
			utils.InternalServerErrorResponse(c, err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password changed successfully", nil)
}
