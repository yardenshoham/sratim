package routes

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/yardenshoham/sratim/pkg/services"
	"github.com/yardenshoham/sratim/pkg/web/templates"
	"github.com/yardenshoham/sratim/pkg/web/utils"
)

type GetMovieDTO struct {
	Base64Name string   `param:"base64Name"`
	Chain      []string `query:"chain"`
	Theater    []string `query:"theater"`
}

type PostMovieDTO struct {
	Base64Name string   `param:"base64Name"`
	Chain      []string `form:"chain"`
	Theater    []string `form:"theater"`
}

func GetMovie(c echo.Context) error {
	var dto GetMovieDTO
	if err := c.Bind(&dto); err != nil {
		return fmt.Errorf("failed to bind movie dto: %w", err)
	}
	name, err := base64.URLEncoding.DecodeString(dto.Base64Name)
	if err != nil {
		return fmt.Errorf("failed to decode base64 name: %w", err)
	}
	movie, err := services.GetMovie(string(name))
	if err != nil {
		return fmt.Errorf("failed to get movie: %w", err)
	}

	clearPreferencesURL := c.Request().URL.Path + "/clear"
	err = templates.Movie(movie, dto.Chain, dto.Theater, clearPreferencesURL).Render(c.Response())
	if err != nil {
		return fmt.Errorf("failed to render html: %w", err)
	}
	return nil
}

// UpdateScreeningPreferences updates the screening preferences based on the user's selection.
func UpdateScreeningPreferences(c echo.Context) error {
	var dto PostMovieDTO
	if err := c.Bind(&dto); err != nil {
		return fmt.Errorf("failed to bind movie dto: %w", err)
	}

	chainCookie := &http.Cookie{
		Name:     "chain",
		Value:    base64.URLEncoding.EncodeToString([]byte(strings.Join(dto.Chain, ","))),
		HttpOnly: true,
		Path:     "/",
	}
	theaterCookie := &http.Cookie{
		Name:     "theater",
		Value:    base64.URLEncoding.EncodeToString([]byte(strings.Join(dto.Theater, ","))),
		HttpOnly: true,
		Path:     "/",
	}
	c.SetCookie(chainCookie)
	c.SetCookie(theaterCookie)

	// Build redirect URL with preferences as query parameters
	redirectURL := c.Request().URL.Path
	redirectURL += utils.BuildQueryParams(dto.Chain, dto.Theater)

	return c.Redirect(http.StatusSeeOther, redirectURL)
}

// ClearScreeningPreferences clears the user's screening preferences by removing the cookies.
func ClearScreeningPreferences(c echo.Context) error {
	chainCookie := &http.Cookie{
		Name:     "chain",
		Value:    "",
		HttpOnly: true,
		Path:     "/",
	}
	theaterCookie := &http.Cookie{
		Name:     "theater",
		Value:    "",
		HttpOnly: true,
		Path:     "/",
	}
	c.SetCookie(chainCookie)
	c.SetCookie(theaterCookie)
	return c.Redirect(http.StatusSeeOther, strings.TrimSuffix(c.Request().URL.Path, "/clear"))
}
