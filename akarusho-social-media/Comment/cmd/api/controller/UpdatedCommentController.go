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

type UpdatedCommentController struct {
	Handler *handler.CommentEventHandler
}

func NewUpdatedCommentController(db *gorm.DB, commentPayload payload.CommentPayload, commentDetailsPayload payload.CommentDetailsPayload) *UpdatedCommentController {
	commentRepo := repositoryImpl.NewCommentRepositoryImpl(db)
	commentDetailsRepo := repositoryImpl.NewCommentDetailsRepositoryImpl(db)
	return &UpdatedCommentController{
		Handler: handler.NewCommentEventHandler(db, commentRepo, commentDetailsRepo, commentPayload, commentDetailsPayload),
	}
}

// UpdateComment godoc
// @Summary      Mettre à jour un commentaire
// @Description  Met à jour le contenu d'un commentaire existant
// @Tags         Comment
// @Accept       json
// @Produce      json
// @Param        comment  body      command.CommentUpdatedCommand  true  "Données du commentaire à mettre à jour"
// @Success      200  {object}  dto.MessageResponse  "Commentaire mis à jour avec succès"
// @Failure      400  {object}  dto.MessageResponse  "Erreur de validation"
// @Failure      404  {object}  dto.MessageResponse  "Commentaire non trouvé"
// @Failure      500  {object}  dto.MessageResponse  "Erreur interne du serveur"
// @Router       /v1/comment/comment-update [put]
func (uc *UpdatedCommentController) UpdateComment(c *gin.Context) {
	var cmd command.CommentUpdatedCommand

	// Vérification et binding du JSON
	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{
			Success: false,
			Message: "Binding error " + err.Error(),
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

	_, commentDetails, err := uc.Handler.Update(cmd)
	if err != nil {
		if err.Error() == "comment not found" {
			c.JSON(http.StatusNotFound, dto.MessageResponse{
				Success: false,
				Message: "comment not found",
			})
			return
		}
		if err.Error() == "comment details not found" {
			c.JSON(http.StatusNotFound, dto.MessageResponse{
				Success: false,
				Message: "comment details not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Erreur interne du serveur: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Commentaire mis à jour avec succès",
		Data:    commentDetails,
	})
}
