package controller

import (
	"net/http"

	"test2/cmd/command"

	"github.com/gin-gonic/gin"
)

// CreateUser godoc
// @Summary Créer un nouvel utilisateur
// @Description Ajoute un utilisateur à la base (exemple)
// @Tags users
// @Accept json
// @Produce json
// @Param user body command.UserCreatedCommand true "Utilisateur"
// @Success 200 {object} command.UserCreatedCommand
// @Router /api/users [post]
func CreateUser(c *gin.Context) {
	var cmd command.UserCreatedCommand

	if err := c.ShouldBindJSON(&cmd); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cmd)
}
