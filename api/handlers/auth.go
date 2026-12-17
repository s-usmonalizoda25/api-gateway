package handlers

import "github.com/gin-gonic/gin"

// roleAdmin совпадает с USER_ROLE_ADMIN в user.proto.
const roleAdmin = 2

// getAuthContext достаёт из контекста данные, которые положил AuthMiddleware.
// JSON-числа после разбора JWT приходят как float64, поэтому приводим через проверку
// типа: прямое userID.(float64) без ok роняло бы обработчик в панику.
func getAuthContext(c *gin.Context) (userID int64, isAdmin bool, ok bool) {
	uidRaw, exists := c.Get("user_id")
	if !exists {
		return 0, false, false
	}
	uidFloat, valid := uidRaw.(float64)
	if !valid || uidFloat <= 0 {
		return 0, false, false
	}

	roleRaw, _ := c.Get("role")
	if roleFloat, valid := roleRaw.(float64); valid {
		isAdmin = int(roleFloat) == roleAdmin
	}

	return int64(uidFloat), isAdmin, true
}
