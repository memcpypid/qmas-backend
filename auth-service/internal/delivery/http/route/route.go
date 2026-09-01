package route

import (
	"auth-service/internal/delivery/http/handler"
	"auth-service/internal/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	authHandler *handler.AuthHandler,
	daerahHandler *handler.DaerahHandler,
	wilayahHandler *handler.WilayahHandler,
	ecommerceHandler *handler.EcommerceHandler,
) {
	api := router.Group("/api")
	api.Use(gzip.Gzip(gzip.BestCompression))
	api.Use(middleware.GatewayIdentity())

	// Public
	api.POST("/user/_login", authHandler.Login)
	api.POST("/refresh-token", authHandler.RefreshToken)

	// Authorization sudah ditegakkan API Gateway.
	auth := api.Group("")
	auth.DELETE("/user/_logout", authHandler.Logout)
	auth.POST("/user/_register/admin", authHandler.RegisterAdmin)
	auth.GET("/user/admin", authHandler.GetAllUserAdmin)
	auth.GET("/user/user-auth-admin", authHandler.GetUserAuthAdmin)
	auth.GET("/user/user-auth-gudang", authHandler.GetUserAuthAdmin)
	auth.PUT("/user/admin/:user_id", authHandler.UpdateAdminGudang)
	auth.PUT("/user/me", authHandler.UpdateUserAuth)
	auth.DELETE("/user/admin/:user_id", authHandler.DeleteUser)

	// Daerah
	auth.GET("/daerah", daerahHandler.GetAllDaerah)
	auth.GET("/daerah/:id", daerahHandler.GetDaerahByID)
	auth.GET("/daerah/wilayah/:id", daerahHandler.GetDaerahByWilayah)
	auth.POST("/daerah", daerahHandler.CreateDaerah)
	auth.PUT("/daerah/:id", daerahHandler.UpdateDaerah)
	auth.DELETE("/daerah/:id", daerahHandler.DeleteDaerah)

	// Wilayah
	auth.GET("/wilayah", wilayahHandler.GetAllWilayah)
	auth.POST("/wilayah/import", wilayahHandler.ImportWilayah)
	auth.GET("/wilayah/:id", wilayahHandler.GetWilayahByID)
	auth.POST("/wilayah", wilayahHandler.CreateWilayah)
	auth.PUT("/wilayah/:id", wilayahHandler.UpdateWilayah)
	auth.DELETE("/wilayah/:id", wilayahHandler.DeleteWilayah)

	// Ecommerce Auth - Public
	api.POST("/ecommerce/_login", ecommerceHandler.Login)
	api.POST("/ecommerce/refresh-token", ecommerceHandler.RefreshToken)

	// Ecommerce - Authenticated
	ecomm := api.Group("/ecommerce")
	ecomm.DELETE("/_logout", ecommerceHandler.Logout)
	ecomm.GET("/me", ecommerceHandler.GetCurrentUserEcommerce)
	ecomm.GET("/user-auth", ecommerceHandler.GetUserAuthEcommerce)
	ecomm.POST("/verify", ecommerceHandler.VerifikasiAkunEcommerce)
	ecomm.GET("/user", ecommerceHandler.GetAllUserEcommerce)
	ecomm.POST("/user/_register", ecommerceHandler.Register)
	ecomm.DELETE("/user/batch", ecommerceHandler.DeleteBatchUserEcommerce)
	ecomm.GET("/user/:user_id", ecommerceHandler.GetUserEcommerceByID)
	ecomm.PUT("/user/:user_id", ecommerceHandler.UpdateUserEcommerce)
	ecomm.DELETE("/user/:user_id", ecommerceHandler.DeleteUserEcommerce)

	// Internal endpoint (no auth middleware - called by other services)
	internal := router.Group("/internal")
	internal.POST("/auth/validate", authHandler.InternalValidateToken)
	internal.POST("/auth/admin-user-list", authHandler.InternalGetAdminUserList)
	internal.POST("/ecommerce-user/by-ids", ecommerceHandler.InternalGetEcommerceUserByDataUserIDs)
}
