package controllers

import (
	"net/http"
	"share/cmd/api/dto"
	"share/query/api/handler"

	"github.com/gin-gonic/gin"
)

type LookupShareController struct {
	ShareQueryHandler *handler.ShareQueryHandler
}

func NewLookupShareController(shareQueryHandler *handler.ShareQueryHandler) *LookupShareController {
	return &LookupShareController{
		ShareQueryHandler: shareQueryHandler,
	}
}

// ShowShares godoc
// @Summary      Retrieve all shares
// @Description  Récupère la liste de tous les partages enregistrés.
// @Tags         Share
// @Accept       json
// @Produce      json
// @Success      200 {object} dto.MessageResponse "Liste des partages récupérée avec succès"
// @Failure      500 {object} dto.MessageResponse "Échec de la récupération des partages"
// @Router       /v1/share/lookup-share [get]
func (sc *LookupShareController) ShowShares(c *gin.Context) {
	shares, err := sc.ShareQueryHandler.GetShare()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Failed to retrieve shares",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Shares retrieved successfully",
		Data:    shares,
	})
}

// FindByCode godoc
// @Summary      Retrieve share by share code
// @Description  Récupère un partage en fonction de son code unique.
// @Tags         Share
// @Accept       json
// @Produce      json
// @Param        shareCode path string true "Share Code"
// @Success      200 {object} dto.MessageResponse "Partage trouvé avec succès"
// @Failure      404 {object} dto.MessageResponse "Partage non trouvé"
// @Failure      500 {object} dto.MessageResponse "Erreur interne du serveur"
// @Router       /v1/share/lookup-share/{shareCode} [get]
func (sc *LookupShareController) FindByCode(c *gin.Context) {
	shareCode := c.Param("shareCode")
	share, err := sc.ShareQueryHandler.FindByShareCode(shareCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}
	if share == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{
			Success: false,
			Message: "Share not found",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Share retrieved successfully",
		Data:    share,
	})
}
