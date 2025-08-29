package cinema

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/yardenshoham/sratim/pkg/services"
)

type HotCinema struct{}

func (c HotCinema) Name() string {
	return "הוט סינמה"
}

type hotCinemaTheater struct {
	ID   int
	Name string
}

var hotCinemaTheatersRegex = regexp.MustCompile(`app.theaters = (\[.+\]);`)

var hotCinemaTheaterIDToName map[int]string

func (c HotCinema) theaterIDToName(ctx context.Context, theaterID int) (string, error) {
	if len(hotCinemaTheaterIDToName) == 0 {
		req, err := http.NewRequestWithContext(ctx, "GET", "https://hotcinema.co.il/", nil)
		if err != nil {
			return "", fmt.Errorf("failed to create request for hot cinema home page: %w", err)
		}
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			return "", fmt.Errorf("failed to get hot cinema home page: %w", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			var body bytes.Buffer
			_, err = io.Copy(&body, response.Body)
			if err != nil {
				return "", fmt.Errorf("failed to read response body for hot cinema home page: %w", err)
			}
			return "", fmt.Errorf("failed to get hot cinema home page: %s", body.String())
		}
		var bodyBuffer bytes.Buffer
		if _, err := io.Copy(&bodyBuffer, response.Body); err != nil {
			return "", fmt.Errorf("failed to read response body for hot cinema home page: %w", err)
		}
		theatersJSONArrayMatch := hotCinemaTheatersRegex.FindSubmatch(bodyBuffer.Bytes())
		if len(theatersJSONArrayMatch) == 0 {
			return "", errors.New("failed to find theaters json array in hot cinema home page")
		}
		if len(theatersJSONArrayMatch) > 2 {
			return "", fmt.Errorf("failed to find theaters json array as found %d matches in hot cinema home page", len(theatersJSONArrayMatch))
		}
		theatersJSONArray := theatersJSONArrayMatch[1]
		var theaters []hotCinemaTheater
		err = json.Unmarshal(theatersJSONArray, &theaters)
		if err != nil {
			return "", fmt.Errorf("failed to decode theaters json array in hot cinema home page: %w", err)
		}
		theatersMap := make(map[int]string)
		for _, theater := range theaters {
			if _, exists := theatersMap[theater.ID]; exists {
				continue
			}
			theatersMap[theater.ID] = strings.TrimSpace(theater.Name)
		}
		hotCinemaTheaterIDToName = theatersMap
	}
	return hotCinemaTheaterIDToName[theaterID], nil
}

type hotCinemaDate struct {
	Date      string
	TheaterID int
	Is3D      bool
	IsVIP     bool
}
type hotCinemaMovie struct {
	MovieName string
	Dates     []hotCinemaDate
}
type hotCinemaEvents struct {
	TheaterEvents []hotCinemaMovie
}

func (c HotCinema) GetScreenings(ctx context.Context) ([]services.ExternalScreening, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://hotcinema.co.il/tickets/TheaterEvents2?movieid=undefined&date=&theatreid=&site=undefined&time=&type=undefined&lang=&kinorai=undefined&genreId=0&screentype=&subdub=&isnew=false", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for hot cinema screenings: %w", err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get hot cinema screenings: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		var body bytes.Buffer
		_, err = io.Copy(&body, response.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body for hot cinema screenings: %w", err)
		}
		return nil, fmt.Errorf("failed to get hot cinema screenings for hot cinema, status code %d: %s", response.StatusCode, body.String())
	}
	var events hotCinemaEvents
	err = json.NewDecoder(response.Body).Decode(&events)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hot cinema screenings: %w", err)
	}
	var screenings []services.ExternalScreening
	for _, movie := range events.TheaterEvents {
		for _, date := range movie.Dates {
			time, err := time.Parse("2006-01-02T15:04:05", date.Date)
			if err != nil {
				return nil, fmt.Errorf("failed to parse hot cinema screenings date: %w", err)
			}
			theaterName, err := c.theaterIDToName(ctx, date.TheaterID)
			if err != nil {
				return nil, fmt.Errorf("failed to get hot cinema theater name for id %d: %w", date.TheaterID, err)
			}
			screenings = append(screenings, services.ExternalScreening{
				Name:    movie.MovieName,
				Time:    time,
				Theater: theaterName,
				Is3D:    date.Is3D,
				IsVIP:   date.IsVIP,
			})
		}
	}
	return screenings, nil
}
