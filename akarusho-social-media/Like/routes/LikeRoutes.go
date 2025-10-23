package routes

import (
	"like/cmd/api/controller"
	payloadImpl "like/core/payload/Impl"
	"like/query/api/controllers"
	"like/query/api/handler"
	repositoryImpl "like/query/api/repository/impl"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterLikeRoutes(router *gin.Engine, db *gorm.DB) {
	likeRepository := repositoryImpl.NewLikeRepositoryImpl(db)
	likeDetailsRepository := repositoryImpl.NewLikeDetailsRepositoryImpl(db)

	likePayload := payloadImpl.NewLikePayloadImpl(likeRepository, likeDetailsRepository)
	likeDetailsPayload := payloadImpl.NewLikeDetailsPayloadImpl(likeDetailsRepository)

	likeQueryHandler := handler.NewLikeQueryHandler(db, likeRepository)
	lookupLikeController := controllers.NewLookupLikeController(likeQueryHandler)

	likeEventHandler := handler.NewLikeEventHandler(db, likeRepository, likeDetailsRepository, likePayload, likeDetailsPayload)

	createLikeController := controller.NewCreatedLikeController(db, likePayload, likeDetailsPayload)
	dislikeController := controller.NewDislikeLikeController(db, likeEventHandler)

	apiGroup := router.Group("/api")
	{
		apiGroup.POST("v1/like/like-create", createLikeController.CreatedLike)
		apiGroup.GET("v1/like/lookup-like", lookupLikeController.ShowLikes)
		apiGroup.GET("v1/like/lookup-like-code/:likeCode", lookupLikeController.FindByCode)
		apiGroup.POST("v1/like/like-dislike", dislikeController.DislikeLike)
	}
}
