package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevele26/shorten-url/internal/service"
)

const DefaultLenght = 10

type GenPass interface {
	GeneratePassword(c *gin.Context)
}

type genPass struct {
	svc service.GenPass
}

func NewGenPass(svc service.GenPass) GenPass {
	return &genPass{svc: svc}
}

func (g *genPass) GeneratePassword(c *gin.Context) {

	// call service
	password, err := g.svc.GeneratePassword(DefaultLenght)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error" })
		return
	}

	// return result
	c.JSON(http.StatusOK, gin.H{"password": password})
}