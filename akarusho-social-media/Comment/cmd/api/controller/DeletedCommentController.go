package controller

import (
	"comment/cmd/api/dto"
	"comment/query/api/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DeletedCommentController struct {
	Handler *handler.CommentEventHandler
}

func NewDeletedCommentController(handler *handler.CommentEventHandler) *DeletedCommentController {
	return &DeletedCommentController{Handler: handler}
}

// DeleteComment godoc
// @Summary      Supprimer un détail de commentaire
// @Description  Supprime un détail de commentaire spécifique en utilisant son code unique.
//               Si c'était le dernier détail, le commentaire principal sera également supprimé.
// @Tags         Comment
// @Accept       json
// @Produce      json
// @Param        commentDetailsCode  path      string  true  "Code unique du détail du commentaire à supprimer"
// @Success      200  {object}  dto.MessageResponse  "Détail du commentaire supprimé avec succès"
// @Failure      404  {object}  dto.MessageResponse  "Détail du commentaire introuvable"
// @Failure      500  {object}  dto.MessageResponse  "Erreur interne du serveur"
// @Router       /v1/comment/comment-delete/{commentDetailsCode} [delete]
func (dc *DeletedCommentController) DeleteComment(c *gin.Context) {
	commentDetailsCode := c.Param("commentDetailsCode")

	if err := dc.Handler.Delete(commentDetailsCode); err != nil {
		if err.Error() == "comment details not found" {
			c.JSON(http.StatusNotFound, dto.MessageResponse{
				Success: false,
				Message: "Détails du commentaire introuvables",
			})
			return
		}
		if err.Error() == "comment not found" {
			c.JSON(http.StatusNotFound, dto.MessageResponse{
				Success: false,
				Message: "Commentaire introuvable",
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
		Message: "Détail du commentaire supprimé avec succès",
	})
}
