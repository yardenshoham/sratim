package web

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/yardenshoham/sratim/pkg/web/routes"
)

// StartServer starts the web server hosting the sratim website.
func StartServer(ctx context.Context, logger *slog.Logger) error {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.GET("/", routes.Home)
	e.GET("/movies/:base64Name", routes.GetMovie)
	e.POST("/movies/:base64Name", routes.UpdateScreeningPreferences)
	e.POST("/movies/:base64Name/clear", routes.ClearScreeningPreferences)
	port := "1998"
	logger.InfoContext(ctx, "starting server", "port", port)
	err := e.Start(fmt.Sprintf(":%s", port))
	if err != nil {
		return fmt.Errorf("failed to start echo server: %w", err)
	}
	return nil
}
