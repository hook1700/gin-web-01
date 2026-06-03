package router

import (
	"gin-web-01/internal/handler"
	"gin-web-01/internal/middleware"
	"gin-web-01/internal/repository"
	"gin-web-01/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// Setup 装配路由
func Setup(db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.Trace(), middleware.Logger(), middleware.CORS())

	// 依赖注入
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	userSvc := service.NewUserService(userRepo)
	productSvc := service.NewProductService(productRepo)
	orderSvc := service.NewOrderService(orderRepo, productRepo)

	userH := handler.NewUserHandler(userSvc)
	productH := handler.NewProductHandler(productSvc)
	orderH := handler.NewOrderHandler(orderSvc)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Swagger 文档： http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")

	// 公开：注册 / 登录 / 商品浏览
	{
		userGroup := v1.Group("/users")
		userGroup.POST("/register", userH.Register)
		userGroup.POST("/login", userH.Login)

		productGroup := v1.Group("/products")
		productGroup.GET("", productH.List)
		productGroup.GET("/:id", productH.Get)
	}

	// 鉴权
	auth := v1.Group("", middleware.JWTAuth())
	{
		// user
		users := auth.Group("/users")
		users.GET("/me", userH.Profile)
		users.GET("", userH.List)
		users.GET("/:id", userH.Get)
		users.PUT("/:id", userH.Update)
		users.DELETE("/:id", userH.Delete)

		// product (写操作需登录，实际项目可加管理员鉴权)
		products := auth.Group("/products")
		products.POST("", productH.Create)
		products.PUT("/:id", productH.Update)
		products.DELETE("/:id", productH.Delete)

		// order
		orders := auth.Group("/orders")
		orders.POST("", orderH.Create)
		orders.GET("", orderH.List)
		orders.GET("/:id", orderH.Get)
		orders.POST("/:id/pay", orderH.Pay)
		orders.POST("/:id/cancel", orderH.Cancel)
		orders.PUT("/:id/status", orderH.UpdateStatus)
		orders.DELETE("/:id", orderH.Delete)
	}

	return r
}
