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

type CinemaCity struct{} //nolint:revive

func (c CinemaCity) Name() string {
	return "סינמה סיטי"
}

type cinemaCityTheater struct {
	ID   int    `json:"TixTheatreId"`
	Name string `json:"Name"`
}

var cinemaCityTheatersRegex = regexp.MustCompile(`self.ticketsVM.theatersAll\((\[.+\])\);`)

var cinemaCityTheaterIDToName map[int]string

func (c CinemaCity) theaterIDToName(ctx context.Context, theaterID int) (string, error) {
	if len(cinemaCityTheaterIDToName) == 0 {
		req, err := http.NewRequestWithContext(ctx, "GET", "https://www.cinema-city.co.il/", nil)
		if err != nil {
			return "", fmt.Errorf("failed to create request for cinema city home page: %w", err)
		}
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			return "", fmt.Errorf("failed to get cinema city home page: %w", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			var body bytes.Buffer
			_, err = io.Copy(&body, response.Body)
			if err != nil {
				return "", fmt.Errorf("failed to read response body for cinema city home page: %w", err)
			}
			return "", fmt.Errorf("failed to get cinema city home page: %s", body.String())
		}
		var bodyBuffer bytes.Buffer
		if _, err := io.Copy(&bodyBuffer, response.Body); err != nil {
			return "", fmt.Errorf("failed to read response body for cinema city home page: %w", err)
		}
		theatersJSONArrayMatch := cinemaCityTheatersRegex.FindSubmatch(bodyBuffer.Bytes())
		if len(theatersJSONArrayMatch) == 0 {
			return "", errors.New("failed to find theaters json array in cinema city home page")
		}
		if len(theatersJSONArrayMatch) > 2 {
			return "", fmt.Errorf("failed to find theaters json array as found %d matches in cinema city home page", len(theatersJSONArrayMatch))
		}
		theatersJSONArray := theatersJSONArrayMatch[1]
		var theaters []cinemaCityTheater
		err = json.Unmarshal(theatersJSONArray, &theaters)
		if err != nil {
			return "", fmt.Errorf("failed to decode theaters json array in cinema city home page: %w", err)
		}
		theatersMap := make(map[int]string)
		for _, theater := range theaters {
			if _, exists := theatersMap[theater.ID]; exists {
				continue
			}
			theatersMap[theater.ID] = strings.TrimPrefix(theater.Name, c.Name()+" ")
		}
		cinemaCityTheaterIDToName = theatersMap
	}
	return cinemaCityTheaterIDToName[theaterID], nil
}

type cinemaCityDate struct {
	Date      string
	TheaterID int `json:"TheaterId"`
}

type cinemaCityMovie struct {
	Name      string
	Dates     cinemaCityDate
	Pic       string
	VenueType string
}

func cinemaCityImgURL(pic string) string {
	return fmt.Sprintf("https://cdn.modulus.co.il/fetch/cinemacity/w_236,h_350,mode_,v_4f7026f8-2419-4c0e-a835-774fecc120bf41/http://80.178.112.171/images/%s", pic)
}

func (c CinemaCity) GetScreenings(ctx context.Context) ([]services.ExternalScreening, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.cinema-city.co.il/tickets/EventsFlat?TheatreId=0&VenueTypeId=0&date=0", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for cinema city screenings: %w", err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get cinema city screenings: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		var body bytes.Buffer
		_, err = io.Copy(&body, response.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body for cinema city screenings: %w", err)
		}
		return nil, fmt.Errorf("failed to get cinema city screenings, status code %d: %s", response.StatusCode, body.String())
	}
	var movies []cinemaCityMovie
	err = json.NewDecoder(response.Body).Decode(&movies)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cinema city screenings: %w", err)
	}
	var screenings []services.ExternalScreening
	for _, movie := range movies {
		time, err := time.Parse("02/01/2006 15:04", movie.Dates.Date)
		if err != nil {
			return nil, fmt.Errorf("failed to parse cinema city screenings date: %w", err)
		}
		theaterName, err := c.theaterIDToName(ctx, movie.Dates.TheaterID)
		if err != nil {
			return nil, fmt.Errorf("failed to get cinema city theater name for id %d: %w", movie.Dates.TheaterID, err)
		}
		screenings = append(screenings, services.ExternalScreening{
			Name:    movie.Name,
			ImgURL:  cinemaCityImgURL(movie.Pic),
			Time:    time,
			IsVIP:   movie.VenueType == "Vip",
			IsPrime: movie.VenueType == "Prime",
			Theater: theaterName,
		})
	}
	return screenings, nil
}
