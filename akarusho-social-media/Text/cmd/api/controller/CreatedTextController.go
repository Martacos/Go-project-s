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

type CreatedTextController struct {
	Handler *handler.TextEventHandler
}

func NewCreatedTextController(db *gorm.DB, p payload.TextPayload) *CreatedTextController {
	return &CreatedTextController{
		Handler: handler.NewTextEventHandler(db, p),
	}
}

// CreateText godoc
// @Summary      Create a new text
// @Description  Enregistre un nouveau text avec les données fournies dans le body.
// @Tags         Text
// @Accept       json
// @Produce      json
// @Param        text  body      command.TextCreatedCommand  true  "Text Info"
// @Success      201  {object}  dto.MessageResponse
// @Failure      400  {object}  dto.MessageResponse
// @Failure      500  {object}  dto.MessageResponse
// @Router       /v1/text/text-create [post]
func (cc *CreatedTextController) CreatedText(c *gin.Context) {
	var cmd command.TextCreatedCommand
	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{
			Success: false,
			Message: "Binding error: " + err.Error(),
		})
		return
	}

	text, err := cc.Handler.RegisterText(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error creating text: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.MessageResponse{
		Success: true,
		Message: "Text created successfully",
		Data:    text,
	})
}
