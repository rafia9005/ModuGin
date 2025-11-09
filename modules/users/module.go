package users

import (
	"ModuGin/internal/app"
	"ModuGin/internal/pkg/bus"
	"ModuGin/internal/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UsersModule struct {
	logger *logger.Logger
}

func NewModule() app.Module {
	return &UsersModule{}
}

func (m *UsersModule) Name() string {
	return "users"
}

func (m *UsersModule) Initialize(db *gorm.DB, logger *logger.Logger, event *bus.EventBus) error {
	m.logger = logger
	// Initialize repository/service if needed
	return nil
}

func (m *UsersModule) RegisterRoutes(router *gin.RouterGroup, version string) {
	userGroup := router.Group("/users")
	userGroup.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong from users module"})
	})
	userGroup.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "users root"})
	})
	userGroup.GET("", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "users root"})
	})
}

func (m *UsersModule) Migrations() error {
	// Implement DB migration if needed
	return nil
}

func (m *UsersModule) Logger() *logger.Logger {
	return m.logger
}
