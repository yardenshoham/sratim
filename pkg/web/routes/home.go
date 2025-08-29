package routes

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/yardenshoham/sratim/pkg/services"
	"github.com/yardenshoham/sratim/pkg/web/templates"
)

func Home(c echo.Context) error {
	movies, err := services.ListMovies()
	if err != nil {
		return fmt.Errorf("failed to list movies: %w", err)
	}

	// Read preferences from cookies
	var chains, theaters []string

	if chainCookie, err := c.Cookie("chain"); err == nil && chainCookie.Value != "" {
		if decoded, err := base64.URLEncoding.DecodeString(chainCookie.Value); err == nil {
			chainStr := string(decoded)
			if chainStr != "" {
				chains = strings.Split(chainStr, ",")
			}
		}
	}

	if theaterCookie, err := c.Cookie("theater"); err == nil && theaterCookie.Value != "" {
		if decoded, err := base64.URLEncoding.DecodeString(theaterCookie.Value); err == nil {
			theaterStr := string(decoded)
			if theaterStr != "" {
				theaters = strings.Split(theaterStr, ",")
			}
		}
	}

	err = templates.Home(movies, chains, theaters).Render(c.Response())
	if err != nil {
		return fmt.Errorf("failed to render html: %w", err)
	}
	return nil
}
