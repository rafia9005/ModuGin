package app

import (
	"ModuGin/internal/pkg/bus"
	"ModuGin/internal/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module interface {
	Name() string

	Initialize(db *gorm.DB, logger *logger.Logger, event *bus.EventBus) error

	RegisterRoutes(router *gin.RouterGroup, version string)

	Migrations() error

	Logger() *logger.Logger
}
