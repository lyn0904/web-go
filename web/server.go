package web

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

type Server struct {
	*gin.Engine
	c Conf
}

type Conf struct {
	Port uint
}

type Router interface {
	RegisterRoutes(group *gin.RouterGroup)
}

func CreateServer(conf Conf) *Server {
	return &Server{
		Engine: gin.Default(),
		c:      conf,
	}
}

func (s *Server) Register(path string, routers ...Router) {
	group := s.Group(path)
	for _, router := range routers {
		router.RegisterRoutes(group)
	}
}

func (s *Server) Start() error {
	err := s.Run(fmt.Sprintf(":%d", s.c.Port))
	if err != nil {
		return err
	}
	return nil
}
