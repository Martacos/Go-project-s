package routes

import (
	"share/cmd/api/controller"
	payloadImpl "share/core/payload/impl"
	"share/query/api/controllers"
	"share/query/api/handler"
	repositoryImpl "share/query/api/repository/impl"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterShare(router *gin.Engine, db *gorm.DB) {
	shareRepository := repositoryImpl.NewShareRepositoryImpl(db)
	shareDetailsRepository := repositoryImpl.NewShareDetailsRepositoryImpl(db)

	sharePayload := payloadImpl.NewSharePayloadImpl(shareRepository)
	shareDetailsPayload := payloadImpl.NewShareDetailsPayloadImpl(shareDetailsRepository)

	createdShareController := controller.NewCreatedShareController(db, sharePayload, shareDetailsPayload)

	shareQueryHandler := handler.NewShareQueryHandler(db, shareRepository)
	lookupShareController := controllers.NewLookupShareController(shareQueryHandler)

	shareDetailsQueryHandler := handler.NewShareDetailsQueryHandler(db, shareDetailsRepository)
	lookupShareDetailsController := controllers.NewLookupShareDetailsController(shareDetailsQueryHandler)

	apiGroup := router.Group("/api")
	{

		apiGroup.POST("/v1/share/create", createdShareController.CreateShare)

		apiGroup.GET("/v1/share/lookup-share", lookupShareController.ShowShares)
		apiGroup.GET("/v1/share/lookup-share/:shareCode", lookupShareController.FindByCode)

		apiGroup.GET("/v1/share-details/lookup-share-details", lookupShareDetailsController.ShowShareDetails)
		apiGroup.GET("/v1/share-details/lookup-share-details/:shareDetailsCode", lookupShareDetailsController.FindByCode)
	}
}
