package controller

import (
	"net/http"
	"text/cmd/api/command"
	"text/cmd/api/dto"
	"text/core/payload"
	"text/query/api/handler"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UpdatedTextController struct {
	Handler *handler.TextEventHandler
}

func NewUpdatedTextController(db *gorm.DB, p payload.TextPayload) *UpdatedTextController {
	return &UpdatedTextController{
		Handler: handler.NewTextEventHandler(db, p),
	}
}

// UpdateText godoc
// @Summary      Update a text
// @Description  Modifier un texte existant avec les données fournies dans le body.
// @Tags         Text
// @Accept       json
// @Produce      json
// @Param        text  body      command.TextUpdatedCommand  true  "Text Info"
// @Success      200  {object}  dto.MessageResponse
// @Failure      400  {object}  dto.MessageResponse
// @Failure      500  {object}  dto.MessageResponse
// @Router       /v1/text/text-update [put]
func (cc *UpdatedTextController) UpdateText(c *gin.Context) {
	var cmd command.TextUpdatedCommand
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

	updatedText, err := cc.Handler.UpdateText(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error updating text: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Text updated successfully",
		Data:    updatedText,
	})
}
