package dashboard

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Server serves the dashboard UI and cluster API.
type Server struct {
	echo      *echo.Echo
	collector *Collector
}

// NewServer creates a dashboard server.
func NewServer(addr string, collector *Collector) *Server {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Pre(middleware.RemoveTrailingSlash())

	s := &Server{
		echo:      e,
		collector: collector,
	}

	e.GET("/", s.indexHandler)
	e.GET("/api/cluster", s.clusterHandler)
	e.GET("/api/algorithm", s.algorithmHandler)

	s.echo.Server = &http.Server{
		Addr:         addr,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	return s
}

// Start begins listening for HTTP requests.
func (s *Server) Start() error {
	return s.echo.StartServer(s.echo.Server)
}

func (s *Server) indexHandler(c echo.Context) error {
	return c.HTML(http.StatusOK, dashboardHTML)
}

func (s *Server) clusterHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, s.collector.Poll())
}

func (s *Server) algorithmHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, algorithmInfo)
}
