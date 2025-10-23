package controllers

import (
	"net/http"
	"text/cmd/api/dto"
	"text/query/api/handler"

	"github.com/gin-gonic/gin"
)

type LookupTextController struct {
	TextQueryHandler *handler.TextQueryHandler
}

func NewLookupTextController(textQueryHandler *handler.TextQueryHandler) *LookupTextController {
	return &LookupTextController{TextQueryHandler: textQueryHandler}
}

// ShowTexts godoc
// @Summary      Retrieve all texts
// @Description  Récupère la liste de tous les textes enregistrés.
// @Tags         Text
// @Accept       json
// @Produce      json
// @Success      200 {object} dto.MessageResponse "Liste des textes récupérée avec succès"
// @Failure      500 {object} dto.MessageResponse "Échec de la récupération des textes"
// @Router       /v1/text/lookup-text [get]
func (ac *LookupTextController) ShowTexts(c *gin.Context) {
	texts, err := ac.TextQueryHandler.GetTexts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Failed to retrieve the texts",
		})
		return // Ajout du return pour éviter une double réponse
	}
	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Texts retrieved successfully",
		Data:    texts,
	})
}

// FindByCode godoc
// @Summary      Retrieve text by text code
// @Description  Récupère un texte en fonction de son code unique.
// @Tags         Text
// @Accept       json
// @Produce      json
// @Param        textCode path string true "Text Code"
// @Success      200 {object} dto.MessageResponse "Texte trouvé avec succès"
// @Failure      404 {object} dto.MessageResponse "Texte non trouvé"
// @Failure      500 {object} dto.MessageResponse "Erreur interne du serveur"
// @Router       /v1/text/lookup-text-code/{textCode} [get]
func (cc *LookupTextController) FindByCode(c *gin.Context) {
	textCode := c.Param("textCode")
	text, err := cc.TextQueryHandler.FindByTextCode(textCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}

	if text == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{ // Correction : 404 au lieu de 200
			Success: false,
			Message: "Text not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Text retrieved successfully",
		Data:    text,
	})
}
