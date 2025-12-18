package routes

import (
	controllers "dev-fun-go/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", controllers.Health)

	AuthRoutes(r)
}
