package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/stevele26/shorten-url/internal/handler"
	"github.com/stevele26/shorten-url/internal/service"
)

type Engine interface {
	Start() error
}

type engine struct {
	app *gin.Engine
}

func NewEngine() Engine {
	e := &engine{app: gin.Default()}
	e.InitRoutes()

	return e 
}

func (e *engine) Start() error {
	return e.app.Run(fmt.Sprintf(":%d", 8080))
}

// Register handlers
func (e *engine) InitRoutes(){
	// Khoi tao handler
	genPassSvc := service.NewGenPass()
	genPassHandler := handler.NewGenPass(genPassSvc)

	e.app.GET("/genpass", genPassHandler.GeneratePassword)
}