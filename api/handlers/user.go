package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/s-usmonalizoda25/api-gateway/models"
	"github.com/s-usmonalizoda25/api-gateway/pkg/errs"
	userpb "github.com/s-usmonalizoda25/protoCinemaService/gen/user"
	"google.golang.org/grpc/metadata"
)

const (
	accessTokenTTL = 15 * time.Minute
	// Служебный токен нужен на один запрос к user-service при обновлении токена.
	serviceTokenTTL = 30 * time.Second
)

func grpcContext(c *gin.Context) context.Context {
	ctx := c.Request.Context()
	if tokenVal, exists := c.Get("token"); exists {
		if tokenStr, ok := tokenVal.(string); ok {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+tokenStr)
		}
	}
	return ctx
}

// Register
// @Summary Register a new user
// @Description Register a new user with name, email, password, etc.
// @Tags User
// @Accept json
// @Produce json
// @Param request body models.CreateUserRequest true "User Registration Info"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/user/register [post]
func (h *handler) Register(c *gin.Context) {
	var body models.CreateUserRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		errs.HandleValidationError(c, err)
		return
	}

	response, err := h.serviceManager.UserService().Add(c.Request.Context(), &userpb.CreateUserRequest{
		Name:     body.Username,
		Email:    body.Email,
		Password: body.Password,
		Age:      body.Age,
		Phone:    body.Phone,
	})

	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedRegister, err)
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetUser
// @Summary Get User
// @Description Get user by id
// @Tags User
// @Security BearerAuth
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/user/{user_id} [get]
func (h *handler) GetUser(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	response, err := h.serviceManager.UserService().GetByID(grpcContext(c), &userpb.GetUserRequest{
		Id: id,
	})

	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedGetUser, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// Login
// @Summary User Login
// @Description Authenticate user and get tokens
// @Tags User
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login Credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /api/user/login [post]
func (h *handler) Login(c *gin.Context) {
	var body models.LoginRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		errs.HandleValidationError(c, err)
		return
	}

	response, err := h.serviceManager.UserService().Login(c.Request.Context(), &userpb.LoginRequest{
		Email:    body.Email,
		Password: body.Password,
	})

	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedLogin, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":            response.Id,
		"access_token":  response.AccessToken,
		"refresh_token": response.RefreshToken,
	})
}

// GetMyProfile
// @Summary Get My Profile
// @Description Get profile details of the currently authenticated user
// @Tags User
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /api/user/me [get]
func (h *handler) GetMyProfile(c *gin.Context) {
	uid, _, ok := getAuthContext(c)
	if !ok {
		errs.HandleAuthError(c, h.log, errs.MsgUnauthorized)
		return
	}

	response, err := h.serviceManager.UserService().GetByID(grpcContext(c), &userpb.GetUserRequest{
		Id: uid,
	})
	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedGetUser, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// UpdateMyProfile
// @Summary Update My Profile
// @Description Update profile details of the currently authenticated user
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body models.UpdateUserRequest true "Updated Profile Info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /api/user/me [put]
func (h *handler) UpdateMyProfile(c *gin.Context) {
	uid, _, ok := getAuthContext(c)
	if !ok {
		errs.HandleAuthError(c, h.log, errs.MsgUnauthorized)
		return
	}

	var body models.UpdateUserRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		errs.HandleValidationError(c, err)
		return
	}

	_, err := h.serviceManager.UserService().Update(grpcContext(c), &userpb.UpdateUserRequest{
		Id:    uid,
		Name:  body.Username,
		Phone: body.Phone,
	})
	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedUpdateUser, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "profile updated successfully"})
}

// Refresh
// @Summary Refresh access token
// @Tags User
// @Accept json
// @Produce json
// @Router /api/user/refresh [post]
func (h *handler) Refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		errs.HandleValidationError(c, err)
		return
	}

	claims, err := h.jwtParser.Parse(body.RefreshToken)
	if err != nil {
		errs.HandleAuthError(c, h.log, errs.MsgUnauthorized)
		return
	}

	if tokenType, _ := claims["type"].(string); tokenType != "refresh" {
		errs.HandleAuthError(c, h.log, "provided token is not a refresh token")
		return
	}

	uidFloat, ok := claims["user_id"].(float64)
	if !ok {
		errs.HandleAuthError(c, h.log, errs.MsgUnauthorized)
		return
	}
	uid := int64(uidFloat)

	// user-service принимает только access-токены, поэтому для запроса роли
	// выпускаем короткоживущий служебный access-токен на этого же пользователя.
	// Роль берём из базы, а не из refresh-токена: её могли изменить.
	serviceToken, err := h.jwtParser.NewToken(jwt.MapClaims{
		"user_id": uid,
		"type":    "access",
		"exp":     time.Now().Add(serviceTokenTTL).Unix(),
	})
	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedRefresh, err)
		return
	}
	grpcCtx := metadata.AppendToOutgoingContext(c.Request.Context(), "authorization", "Bearer "+serviceToken)
	userResp, err := h.serviceManager.UserService().GetByID(grpcCtx, &userpb.GetUserRequest{Id: uid})
	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedGetUser, err)
		return
	}

	newClaims := jwt.MapClaims{
		"user_id": uid,
		"role":    int32(userResp.Role),
		"type":    "access",
		"exp":     time.Now().Add(accessTokenTTL).Unix(),
	}

	accessString, err := h.jwtParser.NewToken(newClaims)
	if err != nil {
		errs.HandleError(c, h.log, errs.MsgFailedRefresh, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": accessString})
}
