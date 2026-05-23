package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/desap0/OrgStructureApi/internal/config"
	repository "github.com/desap0/OrgStructureApi/internal/repository/postgres"
	departmentSvc "github.com/desap0/OrgStructureApi/internal/service/department"
	employeeSvc "github.com/desap0/OrgStructureApi/internal/service/employee"
	departmentHandler "github.com/desap0/OrgStructureApi/internal/api/http/handler/department"
	employeeHandler "github.com/desap0/OrgStructureApi/internal/api/http/handler/employee"
	apiHTTP "github.com/desap0/OrgStructureApi/internal/api/http"
	"github.com/desap0/OrgStructureApi/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	Config *config.Config
	Logger *zap.Logger
	DB     *gorm.DB
	Server *http.Server
}

func New() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	log, err := logger.NewLogger(cfg.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	database, err := repository.NewPostgres(cfg.DbConnectionString)
	if err != nil {
		_ = log.Sync()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	router, err := buildRouter(database, log)
	if err != nil {
		_ = log.Sync()
		closeDB(database)

		return nil, fmt.Errorf("build router: %w", err)
	}

	server := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &App{
		Config: cfg,
		Logger: log,
		DB:     database,
		Server: server,
	}, nil
}

func (a *App) Run() error {
	a.Logger.Info("server is running", zap.String("address", a.Config.ServerAddress))

	err := a.Server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen and serve: %w", err)
	}

	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	a.Logger.Info("shutting down server")

	if err := a.Server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}

	a.Logger.Info("server stopped")

	return nil
}

func (a *App) Close() {
	if a.DB != nil {
		closeDB(a.DB)
	}

	if a.Logger != nil {
		_ = a.Logger.Sync()
	}
}

func ShutdownContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

func buildRouter(database *gorm.DB, log *zap.Logger) (http.Handler, error) {
	departmentRepo := repository.NewDepartmentRepository(database)
	employeeRepo := repository.NewEmployeeRepository(database)

	departmentService := departmentSvc.NewDepartmentService(departmentRepo, employeeRepo)
	employeeService := employeeSvc.NewEmployeeService(employeeRepo, departmentRepo)

	departmentHandler := departmentHandler.NewDepartmentHandler(departmentService, log)
	employeeHandler := employeeHandler.NewEmployeeHandler(employeeService, log)

	router := apiHTTP.NewRouter(departmentHandler, employeeHandler, log)

	return router, nil
}

func closeDB(database *gorm.DB) {
	sqlDB, err := database.DB()
	if err != nil {
		return
	}

	_ = sqlDB.Close()
}