package routes

import (
	"comment/cmd/api/controller"
	payloadImpl "comment/core/payload/impl"
	"comment/query/api/controllers"
	"comment/query/api/handler"
	repositoryImpl "comment/query/api/repository/impl"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterComment(router *gin.Engine, db *gorm.DB) {
	commentRepository := repositoryImpl.NewCommentRepositoryImpl(db)
	commentDetailsRepository := repositoryImpl.NewCommentDetailsRepositoryImpl(db)

	commentPayload := payloadImpl.NewCommentPayloadImpl(commentRepository)
	commentDetailsPayload := payloadImpl.NewCommentDetailsPayloadImpl(commentDetailsRepository)

	commentQueryHandler := handler.NewCommentQueryHandler(db, commentRepository)
	commentEventHandler := handler.NewCommentEventHandler(db, commentRepository, commentDetailsRepository, commentPayload, commentDetailsPayload)
	commentDetailsQueryHandler := handler.NewCommentDetailsQueryHandler(db, commentDetailsRepository)

	lookupCommentController := controllers.NewLookupCommentController(commentQueryHandler)
	lookupCommentDetailsController := controllers.NewLookupCommentDetailsController(commentDetailsQueryHandler)
	createCommentController := controller.NewCreatedCommentController(db, commentPayload, commentDetailsPayload)
	deleteCommentController := controller.NewDeletedCommentController(commentEventHandler)

	apiGroup := router.Group("/api")
	{
		apiGroup.POST("v1/comment/comment-create", createCommentController.CreatedComment)
		apiGroup.GET("v1/comment/lookup-comment", lookupCommentController.ShowComments)
		apiGroup.GET("v1/comment/lookup-like-code/:commentCode", lookupCommentController.FindByCode)
		apiGroup.DELETE("v1/comment/comment-delete/:commentDetailsCode", deleteCommentController.DeleteComment)

		apiGroup.GET("v1/comment-details/lookup-comment-details", lookupCommentDetailsController.ShowCommentDetails)
		apiGroup.GET("/v1/commentDetails/lookup-comment-code/:commentDetailsCode", lookupCommentDetailsController.FindByCodes)
	}
}
