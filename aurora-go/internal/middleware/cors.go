package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORS 跨域中间件，允许前端Vue应用跨域访问API
func CORS() gin.HandlerFunc {
	// BUG-008：禁止 "*" + AllowCredentials 并存（违反 CORS 规范且存在跨站凭证风险）
	allowOrigins := []string{
		"https://www.aqi125.cn",
		"https://aqi125.cn",
		"https://admin.aqi125.cn",
		"https://ws.aqi125.cn",
		"https://dai.aqi125.cn",
		"http://localhost:5173",
		"http://localhost:8080",
	}
	return cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Requested-With", "X-Article-Access-Token"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}
