package controllers

import (
	"like/cmd/api/dto"
	"like/query/api/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LookupLikeController struct {
	LikeQueryHandler *handler.LikeQueryHandler
}

func NewLookupLikeController(likeQueryHandler *handler.LikeQueryHandler) *LookupLikeController {
	return &LookupLikeController{
		LikeQueryHandler: likeQueryHandler,
	}
}

// ShowLikes godoc
// @Summary      Retrieve all like
// @Description  Récupère la liste de tous les likes enregistrés.
// @Tags         Like
// @Accept       json
// @Produce      json
// @Success      200 {object} dto.MessageResponse "Liste des likes récupérée avec succès"
// @Failure      500 {object} dto.MessageResponse "Échec de la récupération des likes"
// @Router       /v1/like/lookup-like [get]
func (ac *LookupLikeController) ShowLikes(c *gin.Context) {
	likes, err := ac.LikeQueryHandler.GetLike()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Failed to retrieve the likes",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Likes retrieved successfully",
		Data:    likes,
	})
}

// FindByCode godoc
// @Summary      Retrieve like by like code
// @Description  Récupère un like en fonction de son code unique.
// @Tags         Like
// @Accept       json
// @Produce      json
// @Param        likeCode path string true "Like Code"
// @Success      200 {object} dto.MessageResponse "Like trouvé avec succès"
// @Failure      404 {object} dto.MessageResponse "Like non trouvé"
// @Failure      500 {object} dto.MessageResponse "Erreur interne du serveur"
// @Router       /v1/like/lookup-like-code/{likeCode} [get]
func (cc *LookupLikeController) FindByCode(c *gin.Context) {
	likeCode := c.Param("likeCode")
	like, err := cc.LikeQueryHandler.FindLikeByCode(likeCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}

	if like == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{
			Success: false,
			Message: "Like not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Like retrieved successfully",
		Data:    like,
	})
}
