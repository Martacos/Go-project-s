package routes

import (
	"text/cmd/api/controller"
	payloadImpl "text/core/payload/Impl"
	"text/query/api/controllers"
	"text/query/api/handler"
	repositoryImpl "text/query/api/repository/impl"

	"github.com/gin-gonic/gin"

	"gorm.io/gorm"
)

func RegisterTextRoutes(router *gin.Engine, db *gorm.DB) {
	textRepository := repositoryImpl.NewTextRepositoryImpl(db)
	textPayload := payloadImpl.NewTextPayloadImpl(textRepository)

	createTextController := controller.NewCreatedTextController(db, textPayload)
	updateTextController := controller.NewUpdatedTextController(db, textPayload)
	deleteTextController := controller.NewDeletedTextController(db, textPayload)

	textQueryHandler := handler.NewTextQueryHandler(db, textRepository)
	lookupTextController := controllers.NewLookupTextController(textQueryHandler)

	apiGroup := router.Group("/api")
	{
		apiGroup.POST("/v1/text/text-create", createTextController.CreatedText)
		apiGroup.PUT("/v1/text/text-update", updateTextController.UpdateText)
		apiGroup.GET("/v1/text/lookup-text", lookupTextController.ShowTexts)
		apiGroup.GET("/v1/text/lookup-text-code/:textCode", lookupTextController.FindByCode)
		apiGroup.DELETE("/v1/text/text-delete/:textCode", deleteTextController.DeleteText)
	}

}
