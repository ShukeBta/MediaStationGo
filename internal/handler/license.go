package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// licenseStatusHandler keeps older admin clients working without an activation,
// a license record, or a call to an external service.
func licenseStatusHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"active":           false,
		"activation":       nil,
		"license_required": false,
		"max_users":        nil,
		"unlimited_users":  true,
		"message":          "无需授权，用户数量不限。",
	})
}
