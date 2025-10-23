package controller

import (
	"net/http"
	"text/cmd/api/dto"
	"text/core/payload"
	"text/query/api/handler"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DeletedTextController struct {
	Handler *handler.TextEventHandler
}

func NewDeletedTextController(db *gorm.DB, p payload.TextPayload) *DeletedTextController {
	return &DeletedTextController{
		Handler: handler.NewTextEventHandler(db, p),
	}
}

// DeleteText godoc
// @Summary      Delete a text
// @Description  Supprime un texte en fonction de son text_code.
// @Tags         Text
// @Accept       json
// @Produce      json
// @Param        textCode path string true "Text Code à supprimer"
// @Success      200 {object} dto.MessageResponse
// @Failure      400 {object} dto.MessageResponse "Bad Request - textCode is required"
// @Failure      500 {object} dto.MessageResponse "Internal Server Error - Could not delete text"
// @Router       /v1/text/text-delete/{textCode} [delete]
func (dc *DeletedTextController) DeleteText(c *gin.Context) {
	textCode := c.Param("textCode")

	if textCode == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{
			Success: false,
			Message: "Text code is required",
		})
		return
	}

	if err := dc.Handler.DeleteText(textCode); err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error deleting text: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Text deleted successfully",
	})
}
