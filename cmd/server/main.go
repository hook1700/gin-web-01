package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "gin-web-01/docs" // swagger docs
	"gin-web-01/internal/middleware"
	"gin-web-01/internal/model"
	"gin-web-01/internal/router"
	"gin-web-01/pkg/config"
	"gin-web-01/pkg/database"
	"gin-web-01/pkg/logger"
	"gin-web-01/pkg/redis"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// @title           gin-web-01 API
// @version         1.0
// @description     基于 Gin + GORM 的电商示例项目接口文档
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 请在此输入 "Bearer {token}"，注意 Bearer 与 token 之间有一个空格
func main() {
	configPath := flag.String("c", "config/config.yaml", "config file path")
	flag.Parse()

	// 1. 配置
	cfg, err := config.Init(*configPath)
	if err != nil {
		fmt.Printf("init config failed: %v\n", err)
		os.Exit(1)
	}

	// 2. 日志
	if err := logger.Init(cfg.Log); err != nil {
		fmt.Printf("init logger failed: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()
	logger.Info("config & logger initialized")

	// 3. 数据库
	db, err := database.Init(cfg.Database)
	if err != nil {
		logger.Fatal("init mysql failed", zap.Error(err))
	}
	defer database.Close()

	// 4. 自动迁移(可选，生产建议用 SQL 脚本)
	migrateModels := []interface{}{
		&model.User{},
		&model.Product{},
		&model.Order{},
		&model.OrderItem{},
	}
	if cfg.Log.MySQLEnabled {
		migrateModels = append(migrateModels, &model.AccessLog{})
	}
	if err := database.AutoMigrate(migrateModels...); err != nil {
		logger.Fatal("auto migrate failed", zap.Error(err))
	}
	logger.Info("database ready")

	// 4.1 开启访问日志写入 MySQL（按配置）
	if cfg.Log.MySQLEnabled {
		middleware.EnableMySQLAccessLog(db, cfg.Log.MySQLTable)
		logger.Info("access log -> mysql enabled", zap.String("table", cfg.Log.MySQLTable))
	}

	// 5. Redis (失败只警告)
	if _, err := redis.Init(cfg.Redis); err != nil {
		logger.Warn("init redis failed, continue without redis", zap.Error(err))
	} else {
		defer redis.Close()
		logger.Info("redis ready")
	}

	// 6. Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 7. 路由
	r := router.Setup(db)

	// 8. HTTP server + 优雅关闭
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	go func() {
		logger.Info("server starting", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("listen failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	logger.Info("server exited")
}
