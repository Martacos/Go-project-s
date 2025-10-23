package controllers

import (
	"comment/cmd/api/dto"
	"comment/query/api/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LookupCommentDetailsController struct {
	CommentDetailsQueryHandler *handler.CommentDetailsQueryHandler
}

func NewLookupCommentDetailsController(commentDetailsQueryHandler *handler.CommentDetailsQueryHandler) *LookupCommentDetailsController {
	return &LookupCommentDetailsController{
		CommentDetailsQueryHandler: commentDetailsQueryHandler,
	}
}

// ShowCommentDetails godoc
// @Summary      Retrieve all comment details
// @Description  Récupère la liste de tous les details des commentaires enregistrés.
// @Tags         CommentDetails
// @Accept       json
// @Produce      json
// @Success      200 {object} dto.MessageResponse "Liste des details du commentaires récupérée avec succès"
// @Failure      500 {object} dto.MessageResponse "Échec de la récupération des details du commentaires"
// @Router       /v1/comment-details/lookup-comment-details [get]
func (ac *LookupCommentDetailsController) ShowCommentDetails(c *gin.Context) {
	commentDetails, err := ac.CommentDetailsQueryHandler.GetCommentDetails()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Failed to retrieve the comments details",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Comments Details retrieved successfully",
		Data:    commentDetails,
	})
}

// FindByCode godoc
// @Summary      Retrieve commentDetails by commentDetails code
// @Description  Récupère les details du commentaire en fonction de son code unique.
// @Tags         CommentDetails
// @Accept       json
// @Produce      json
// @Param        commentDetailsCode path string true "CommentDetails Code"
// @Success      200 {object} dto.MessageResponse "Details du Comment trouvé avec succès"
// @Failure      404 {object} dto.MessageResponse "Comment non trouvé"
// @Failure      500 {object} dto.MessageResponse "Erreur interne du serveur"
// @Router       /v1/commentDetails/lookup-comment-code/{commentDetailsCode} [get]
func (cc *LookupCommentDetailsController) FindByCodes(c *gin.Context) {
	commentDetailsCode := c.Param("commentDetailsCode")
	commentDetails, err := cc.CommentDetailsQueryHandler.GetCommentDetailsByCode(commentDetailsCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}

	if commentDetails == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{
			Success: false,
			Message: "Comment details not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Comment Details retrieved successfully",
		Data:    commentDetails,
	})
}
