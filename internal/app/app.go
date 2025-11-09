package app

import (
	"ModuGin/internal/pkg/bus"
	"ModuGin/internal/pkg/config"
	"ModuGin/internal/pkg/database"
	"ModuGin/internal/pkg/logger"
	"ModuGin/internal/pkg/server"
	"fmt"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// App represents the application
type App struct {
	db      *gorm.DB
	server  *server.ServerContext
	modules []Module
	r       *gin.Engine
	logger  *logger.Logger
}

// NewApp creates a new application
func NewApp(cfg *logger.Config) (*App, error) {
	appLogger, err := logger.NewLogger(*cfg, config.GetString("server.app_name"))
	if err != nil {
		return nil, err
	}
	defer appLogger.Sync()
	return &App{
		modules: make([]Module, 0),
		logger:  appLogger,
	}, nil
}

// RegisterModule registers a module with the application
func (a *App) RegisterModule(module Module) {
	a.modules = append(a.modules, module)
	a.logger.Info("Registered module: %s", module.Name())
}

// Initialize initializes the application
func (a *App) Initialize() error {
	a.logger.Info("Initializing application...")

	// Initialize database
	var err *error
	a.db, err = a.SetDatabase().OpenDB()
	if err != nil {
		a.logger.Error("Failed to initialize database: %v", err)
		return *err
	}
	database.DB = a.db

	// event bus initialization
	event := bus.NewEventBus()

	// initialize Gin router
	a.r = gin.New()
	a.r.Use(gin.Logger())
	a.r.Use(gin.Recovery())
	a.r.Use(cors.Default())

	// (Optional) Set up custom validator for Gin here if needed
	// Gin uses go-playground/validator by default

	// Initialize modules
	for _, module := range a.modules {
		a.logger.Info("Initializing module: %s", module.Name())
		moduleLogger := a.logger.WithPrefix(module.Name())
		if err := module.Initialize(a.db, moduleLogger, event); err != nil {
			a.logger.Error("Failed to initialize module %s: %v", module.Name(), err)
			return err
		}
		a.logger.Info("Module initialized: %s", module.Name())
	}

	// Run migrations for all modules
	for _, module := range a.modules {
		err := module.Migrations()
		if err != nil {
			a.logger.Error("Failed to run migrations for module %s: %v", module.Name(), err)
		}
		a.logger.Info("Migrations completed for module: %s", module.Name())
	}

	// Initialize HTTP server
	a.server = a.SetServer()
	a.server.Handler = a.r

	// api version
	version := fmt.Sprintf("/api/v%s", config.GetString("server.api_version"))

	// Register routes for all modules
	for _, module := range a.modules {
		a.logger.Info("Registering routes for module: %s", module.Name())
		group := a.r.Group(version)
		// Make sure RegisterRoutes expects *gin.RouterGroup, not gin.Context or Echo context
		module.RegisterRoutes(group, version)
		a.logger.Info("Routes registered for module: %s", module.Name())
	}

	a.logger.Info("Application initialization completed")

	for _, v := range a.r.Routes() {
		fmt.Printf("PATH: %v | METHOD: %v\n", v.Path, v.Method)
	}

	return nil
}

// Start starts the application
func (a *App) Start() {
	a.logger.Info("Starting server", "host", a.server.Host)
	a.server.Run()
}

// setup database model
func (a *App) SetDatabase() *database.DBModel {
	return &database.DBModel{
		ServerMode:   config.GetString("server.mode"),
		Driver:       config.GetString("database.db_driver"),
		Host:         config.GetString("database.db_host"),
		Port:         config.GetString("database.db_port"),
		Name:         config.GetString("database.db_name"),
		Username:     config.GetString("database.db_username"),
		Password:     config.GetString("database.db_password"),
		MaxIdleConn:  config.GetInt("pool.conn_idle"),
		MaxOpenConn:  config.GetInt("pool.conn_max"),
		ConnLifeTime: config.GetInt("pool.conn_lifetime"),
	}
}

// Setup Web Server
func (a *App) SetServer() *server.ServerContext {
	return &server.ServerContext{
		Host:         ":" + config.GetString("server.port"),
		ReadTimeout:  time.Duration(config.GetInt("server.http_timeout")),
		WriteTimeout: time.Duration(config.GetInt("server.http_timeout")),
		Logger:       a.logger, // pass logger to server
	}
}
