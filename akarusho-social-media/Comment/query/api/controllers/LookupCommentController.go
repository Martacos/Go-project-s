package controllers

import (
	"comment/cmd/api/dto"
	"comment/query/api/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LookupCommentController struct {
	CommentQueryHandler *handler.CommentQueryHandler
}

func NewLookupCommentController(commentQueryHandler *handler.CommentQueryHandler) *LookupCommentController {
	return &LookupCommentController{
		CommentQueryHandler: commentQueryHandler,
	}
}

// ShowComments godoc
// @Summary      Retrieve all comments
// @Description  Récupère la liste de tous les commentaires enregistrés.
// @Tags         Comment
// @Accept       json
// @Produce      json
// @Success      200 {object} dto.MessageResponse "Liste des commentaires récupérée avec succès"
// @Failure      500 {object} dto.MessageResponse "Échec de la récupération des commentaires"
// @Router       /v1/comment/lookup-comment [get]
func (ac *LookupCommentController) ShowComments(c *gin.Context) {
	comments, err := ac.CommentQueryHandler.GetComment()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Failed to retrieve the comments",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Comments retrieved successfully",
		Data:    comments,
	})
}

// FindByCode godoc
// @Summary      Retrieve comment by comment code
// @Description  Récupère un commentaire en fonction de son code unique.
// @Tags         Comment
// @Accept       json
// @Produce      json
// @Param        commentCode path string true "Comment Code"
// @Success      200 {object} dto.MessageResponse "Comment trouvé avec succès"
// @Failure      404 {object} dto.MessageResponse "Comment non trouvé"
// @Failure      500 {object} dto.MessageResponse "Erreur interne du serveur"
// @Router       /v1/comment/lookup-like-code/{commentCode} [get]
func (cc *LookupCommentController) FindByCode(c *gin.Context) {
	commentCode := c.Param("commentCode")
	comment, err := cc.CommentQueryHandler.FindByCommentCode(commentCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}

	if comment == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{
			Success: false,
			Message: "Comment not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Comment retrieved successfully",
		Data:    comment,
	})
}
