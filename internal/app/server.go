package app

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Port   string
	Engine *gin.Engine
}

func NewServer(engine *gin.Engine, port string) *Server {
	return &Server{Engine: engine, Port: port}
}

func (s *Server) Run() error {
	return s.Engine.Run(fmt.Sprintf(":%s", s.Port))
}
