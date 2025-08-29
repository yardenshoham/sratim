package cinema

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/yardenshoham/sratim/pkg/services"
)

type Movieland struct{}

func (c Movieland) Name() string {
	return "מובילנד"
}

type movielandDate struct {
	Date        string
	TheaterName string
	ThreeD      bool
	IsVIP       bool `json:"IsVip"`
}

type movielandMovie struct {
	Name  string
	Dates []movielandDate
	Pic   string
}

func movielandImgURL(pic string) string {
	return fmt.Sprintf("https://movieland.co.il/images/%s?w=236&h=350&mode=crop", pic)
}

func (c Movieland) GetScreenings(ctx context.Context) ([]services.ExternalScreening, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://movieland.co.il/api/Events?&TheatreId=0&MovieId=&HebrewSubs=&Dubbed=&ThreeD=&isVenueUpgrated=&isForSelectedTheaterOnly=true&isHFR3D=false&isHideVODRent=true", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for movieland screenings: %w", err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get movieland screenings: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		var body bytes.Buffer
		_, err = io.Copy(&body, response.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body for movieland screenings: %w", err)
		}
		return nil, fmt.Errorf("failed to get movieland screenings, status code %d: %s", response.StatusCode, body.String())
	}
	var movies []movielandMovie
	err = json.NewDecoder(response.Body).Decode(&movies)
	if err != nil {
		return nil, fmt.Errorf("failed to decode movieland screenings: %w", err)
	}
	var screenings []services.ExternalScreening
	for _, movie := range movies {
		for _, date := range movie.Dates {
			time, err := time.Parse("2006-01-02T15:04:05", date.Date)
			if err != nil {
				return nil, fmt.Errorf("failed to parse movieland screenings date: %w", err)
			}
			screenings = append(screenings, services.ExternalScreening{
				Name:    movie.Name,
				ImgURL:  movielandImgURL(movie.Pic),
				Time:    time,
				Is3D:    date.ThreeD,
				IsVIP:   date.IsVIP,
				Theater: date.TheaterName,
			})
		}
	}
	return screenings, nil
}
