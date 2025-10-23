package controller

import (
	"comment/cmd/api/command"
	"comment/cmd/api/dto"
	"comment/core/payload"
	"comment/query/api/handler"
	repositoryImpl "comment/query/api/repository/impl"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreatedCommentController struct {
	Handler *handler.CommentEventHandler
}

func NewCreatedCommentController(db *gorm.DB, commentPayload payload.CommentPayload, commentDetailsPayload payload.CommentDetailsPayload) *CreatedCommentController {
	commentRepo := repositoryImpl.NewCommentRepositoryImpl(db)
	commentDetailsRepo := repositoryImpl.NewCommentDetailsRepositoryImpl(db)
	return &CreatedCommentController{
		Handler: handler.NewCommentEventHandler(db, commentRepo, commentDetailsRepo, commentPayload, commentDetailsPayload),
	}
}

// CreateComment godoc
// @Summary      Create a new comment
// @Description  Enregistre un nouveau commentaire avec les données fournies dans le body.
// @Tags         Comment
// @Accept       json
// @Produce      json
// @Param        comment  body      command.CommentCreatedCommand  true  "Comment Info"
// @Success      201  {object}  dto.MessageResponse  "Comment created successfully"
// @Failure      400  {object}  dto.MessageResponse  "Binding or validation error"
// @Failure      500  {object}  dto.MessageResponse  "Internal server error"
// @Router       /v1/comment/comment-create [post]
func (cc *CreatedCommentController) CreatedComment(c *gin.Context) {
	var cmd command.CommentCreatedCommand

	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{
			Success: false,
			Message: "Binding error: " + err.Error(),
		})
		return
	}

	if err := cmd.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{
			Success: false,
			Message: "Validation error: " + err.Error(),
		})
		return
	}

	comment, err := cc.Handler.Create(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error creating comment: " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, dto.MessageResponse{
		Success: true,
		Message: "Comment created successfully",
		Data:    comment,
	})
}
