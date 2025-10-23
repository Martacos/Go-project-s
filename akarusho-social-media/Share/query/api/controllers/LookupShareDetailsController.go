package controllers

import (
	"net/http"
	"share/cmd/api/dto"
	"share/query/api/handler"

	"github.com/gin-gonic/gin"
)

type LookupShareDetailsController struct {
	ShareDetailsQueryHandler *handler.ShareDetailsQueryHandler
}

func NewLookupShareDetailsController(shareDetailsQueryHandler *handler.ShareDetailsQueryHandler) *LookupShareDetailsController {
	return &LookupShareDetailsController{
		ShareDetailsQueryHandler: shareDetailsQueryHandler,
	}
}

// ShowShareDetails godoc
// @Summary      Retrieve all share details
// @Description  Récupère la liste de tous les détails de partage enregistrés.
// @Tags         ShareDetails
// @Accept       json
// @Produce      json
// @Success      200 {object} dto.MessageResponse "Liste des détails de partage récupérée avec succès"
// @Failure      500 {object} dto.MessageResponse "Échec de la récupération des détails de partage"
// @Router       /v1/share-details/lookup-share-details [get]
func (sc *LookupShareDetailsController) ShowShareDetails(c *gin.Context) {
	details, err := sc.ShareDetailsQueryHandler.GetShareDetails()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Failed to retrieve share details",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Share details retrieved successfully",
		Data:    details,
	})
}

// FindByCode godoc
// @Summary      Retrieve share detail by code
// @Description  Récupère un détail de partage en fonction de son code unique.
// @Tags         ShareDetails
// @Accept       json
// @Produce      json
// @Param        shareDetailsCode path string true "Share Details Code"
// @Success      200 {object} dto.MessageResponse "Détail de partage trouvé avec succès"
// @Failure      404 {object} dto.MessageResponse "Détail de partage non trouvé"
// @Failure      500 {object} dto.MessageResponse "Erreur interne du serveur"
// @Router       /v1/share-details/lookup-share-details/{shareDetailsCode} [get]
func (sc *LookupShareDetailsController) FindByCode(c *gin.Context) {
	shareDetailsCode := c.Param("shareDetailsCode")
	details, err := sc.ShareDetailsQueryHandler.FindByShareDetailsCode(shareDetailsCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}
	if details == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{
			Success: false,
			Message: "Share detail not found",
		})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Share detail retrieved successfully",
		Data:    details,
	})
}
