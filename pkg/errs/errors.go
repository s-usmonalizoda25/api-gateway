package errs

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	MsgFailedRegister   = "failed to register user"
	MsgFailedGetUser    = "failed to get user"
	MsgFailedUpdateUser = "failed to update user"

	MsgFailedCreateMovie = "failed to create movie"
	MsgFailedListMovies  = "failed to list movies"
	MsgFailedGetMovie    = "failed to get movie"
	MsgFailedUpdateMovie = "failed to update movie"
	MsgFailedDeleteMovie = "failed to delete movie"

	MsgFailedCreateBooking   = "failed to create booking"
	MsgFailedGetBooking      = "failed to get booking"
	MsgFailedGetUserBookings = "failed to get user bookings"
	MsgFailedCancelBooking   = "failed to cancel booking"

	MsgFailedLogin   = "failed to login"
	MsgFailedRefresh = "failed to refresh token"

	MsgUnauthorized = "unauthorized: invalid or missing token"
	MsgTokenExpired = "token expired"

	MsgForbidden = "forbidden: you do not have permission"
)

func HandleValidationError(c *gin.Context, err error) {
	if _, ok := err.(validator.ValidationErrors); ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
}

func HandleError(c *gin.Context, log *zap.Logger, msg string, err error) {
	st, ok := status.FromError(err)
	if !ok {
		log.Error(msg, zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
		return
	}

	switch st.Code() {
	case codes.AlreadyExists:
		log.Warn(msg, zap.Error(err))
		c.JSON(http.StatusConflict, gin.H{"error": st.Message()})
	case codes.NotFound:
		log.Warn(msg, zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
	case codes.InvalidArgument:
		log.Warn(msg, zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
	case codes.Unauthenticated:
		log.Warn(msg, zap.Error(err))
		c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
	case codes.PermissionDenied:
		log.Warn(msg, zap.Error(err))
		c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
	case codes.FailedPrecondition:
		// Например, повторная отмена уже отменённой брони.
		log.Warn(msg, zap.Error(err))
		c.JSON(http.StatusConflict, gin.H{"error": st.Message()})
	case codes.Unavailable:
		log.Error(msg, zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "service temporarily unavailable"})
	default:
		log.Error(msg, zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
	}
}

func HandleAuthError(c *gin.Context, log *zap.Logger, msg string) {
	log.Warn("auth error", zap.String("message", msg))
	c.JSON(http.StatusUnauthorized, gin.H{"error": msg})
}

func HandleForbiddenError(c *gin.Context, log *zap.Logger, msg string) {
	log.Warn("forbidden error", zap.String("message", msg))
	c.JSON(http.StatusForbidden, gin.H{"error": msg})
}
