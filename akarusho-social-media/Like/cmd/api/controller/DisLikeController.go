package controller

import (
	"like/cmd/api/command"
	"like/cmd/api/dto"
	"like/query/api/handler"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DislikeLikeController struct {
	Handler *handler.LikeEventHandler
}

func NewDislikeLikeController(db *gorm.DB, h *handler.LikeEventHandler) *DislikeLikeController {
	return &DislikeLikeController{
		Handler: h,
	}
}

// DislikeLike godoc
// @Summary      Dislike a like
// @Description  Retire un like d'un utilisateur. Si le compteur de like est supérieur à 1, il est décrémenté ; sinon, le like est supprimé.
// @Tags         Like
// @Accept       json
// @Produce      json
// @Param        like  body      command.LikeDisLikedCommand  true  "Like Disliked Command"
// @Success      200  {object}  dto.MessageResponse  "Dislike processed successfully"
// @Failure      400  {object}  dto.MessageResponse  "Binding or validation error"
// @Failure      500  {object}  dto.MessageResponse  "Internal server error"
// @Router       /v1/like/like-dislike [post]
func (c *DislikeLikeController) DislikeLike(ctx *gin.Context) {
	var cmd command.LikeDisLikedCommand
	if err := ctx.ShouldBindJSON(&cmd); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.MessageResponse{
			Success: false,
			Message: "Binding error: " + err.Error(),
		})
		return
	}

	like, err := c.Handler.Dislike(cmd)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.MessageResponse{
			Success: false,
			Message: "Error processing dislike: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, dto.MessageResponse{
		Success: true,
		Message: "Dislike processed successfully",
		Data:    like,
	})
}
