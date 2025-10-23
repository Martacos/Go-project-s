package controller

import (
	"net/http"
	"share/cmd/api/command"
	"share/cmd/api/dto"
	"share/core/payload"
	"share/query/api/handler"
	repositoryImpl "share/query/api/repository/impl"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreatedShareController struct {
	Handler *handler.ShareEventHandler
}

func NewCreatedShareController(
	db *gorm.DB,
	sharePayload payload.SharePayload,
	shareDetailsPayload payload.ShareDetailsPayload,
) *CreatedShareController {
	shareRepo := repositoryImpl.NewShareRepositoryImpl(db)
	shareDetailsRepo := repositoryImpl.NewShareDetailsRepositoryImpl(db)

	shareHandler := handler.NewShareEventHandler(
		db,
		shareRepo,
		shareDetailsRepo,
		sharePayload,
		shareDetailsPayload,
	)

	return &CreatedShareController{
		Handler: shareHandler,
	}
}

// CreateShare godoc
// @Summary      Crée un nouveau partage
// @Description  Enregistre un nouveau partage avec les données fournies dans le body.
// @Tags         Share
// @Accept       json
// @Produce      json
// @Param        share  body      command.ShareCreatedCommand  true  "Share Info"
// @Success      201  {object}  dto.MessageResponse  "Share created successfully"
// @Failure      400  {object}  dto.MessageResponse  "Binding or validation error"
// @Failure      500  {object}  dto.MessageResponse  "Internal server error"
// @Router       /v1/share/create [post]
func (cc *CreatedShareController) CreateShare(c *gin.Context) {
	var cmd command.ShareCreatedCommand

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

	share, err := cc.Handler.Create(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error creating share: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.MessageResponse{
		Success: true,
		Message: "Share created successfully",
		Data:    share,
	})
}
