package controller

import (
	"like/cmd/api/command"
	"like/cmd/api/dto"
	"like/core/payload"
	"like/query/api/handler"
	repositoryImpl "like/query/api/repository/impl"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreatedLikeController struct {
	Handler *handler.LikeEventHandler
}

func NewCreatedLikeController(db *gorm.DB, likePayload payload.LikePayload, likeDetailsPayload payload.LikeDetailsPayload) *CreatedLikeController {
	likeRepo := repositoryImpl.NewLikeRepositoryImpl(db)
	likeDetailsRepo := repositoryImpl.NewLikeDetailsRepositoryImpl(db)
	return &CreatedLikeController{
		Handler: handler.NewLikeEventHandler(db, likeRepo, likeDetailsRepo, likePayload, likeDetailsPayload),
	}
}

// CreateLike godoc
// @Summary      Create a new like
// @Description  Enregistre un nouveau like avec les données fournies dans le body.
// @Tags         Like
// @Accept       json
// @Produce      json
// @Param        like  body      command.LikeCreatedCommand  true  "Like Info"
// @Success      201  {object}  dto.MessageResponse
// @Failure      400  {object}  dto.MessageResponse
// @Failure      500  {object}  dto.MessageResponse
// @Router       /v1/like/like-create [post]
func (cc *CreatedLikeController) CreatedLike(c *gin.Context) {
	var cmd command.LikeCreatedCommand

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

	like, err := cc.Handler.Create(cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error creating like: " + err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, dto.MessageResponse{
		Success: true,
		Message: "Like created successfully",
		Data:    like,
	})
}
