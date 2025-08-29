package services

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/yardenshoham/sratim/pkg/models"
	"gorm.io/gorm"
)

// ExternalScreening is a Screening from an external API.
type ExternalScreening struct {
	Name    string    // Movie name
	ImgURL  string    // Poster image URL
	Time    time.Time // Date and time of Screening
	Theater string    // Theater name like נתניה
	IsVIP   bool      // Is the screening a VIP screening
	IsPrime bool      // Is the screening a Prime screening
	Is3D    bool      // Is the screening a 3D screening
}

var nonNormalCharactersRegex = regexp.MustCompile(`[^א-ת0-9']+`)

func normalizeMovieName(name string) string {
	name = nonNormalCharactersRegex.ReplaceAllString(name, " ")
	name = strings.ReplaceAll(name, " הסרט", "")
	name = strings.ReplaceAll(name, "אנגלית ", "")
	name = strings.ReplaceAll(name, " אנגלית", "")
	name = strings.ReplaceAll(name, "מדובב לעברית", "מדובב")
	name = nonNormalCharactersRegex.ReplaceAllString(name, " ")
	name = strings.TrimSpace(name)
	return name
}

func normalizeTheaterName(name string) string {
	if name == "כפר-סבא" {
		return "כפר סבא"
	}
	return name
}

// ImportScreeningsForChain imports screenings for a specific cinema chain.
//
// It replaces ALL screenings with the newly fetched ones.
func ImportScreeningsForChain(screenings []ExternalScreening, chainName string) error {
	db, err := models.Db()
	if err != nil {
		return fmt.Errorf("failed to get database store: %w", err)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		// Delete ALL screenings for the specified cinema chain
		if err := tx.Where("chain_name = ?", chainName).Delete(&models.Screening{}).Error; err != nil {
			return fmt.Errorf("failed to delete screenings for cinema chain %s: %w", chainName, err)
		}

		// Process movies first - gather all movies we need
		movieCache := make(map[string]models.Movie)
		for _, screening := range screenings {
			normalizedName := normalizeMovieName(screening.Name)
			if _, exists := movieCache[normalizedName]; !exists {
				// Only process each movie once
				movie := models.Movie{Name: normalizedName}
				if err := tx.Where(models.Movie{Name: normalizedName}).FirstOrCreate(&movie).Error; err != nil {
					return fmt.Errorf("failed to find or create movie %s: %w", normalizedName, err)
				}

				// Update image if needed
				if movie.ImgURL == "" && screening.ImgURL != "" {
					movie.ImgURL = screening.ImgURL
					if err := tx.Model(&movie).Update("img_url", screening.ImgURL).Error; err != nil {
						return fmt.Errorf("failed to update movie with img_url %s: %w", screening.ImgURL, err)
					}
				}

				movieCache[normalizedName] = movie
			}
		}

		// Now batch insert all screenings
		var batchScreenings []models.Screening
		for _, screening := range screenings {
			normalizedName := normalizeMovieName(screening.Name)
			movie := movieCache[normalizedName]

			batchScreenings = append(batchScreenings, models.Screening{
				MovieID:   movie.ID,
				ChainName: chainName,
				Theater:   normalizeTheaterName(screening.Theater),
				Time:      screening.Time,
				IsVIP:     screening.IsVIP,
				IsPrime:   screening.IsPrime,
				Is3D:      screening.Is3D,
			})
		}

		// Perform batch insert if we have screenings to add
		if len(batchScreenings) > 0 {
			if err := tx.Create(&batchScreenings).Error; err != nil {
				return fmt.Errorf("failed to batch create screenings: %w", err)
			}
		}

		return nil
	})
}

// ListMovies fetches all movies that have current or future screenings.
func ListMovies() ([]models.Movie, error) {
	db, err := models.Db()
	if err != nil {
		return nil, fmt.Errorf("failed to get database store: %w", err)
	}

	now := time.Now()
	subQuery := db.Model(&models.Screening{}).
		Select("movie_id, count(*) as screening_count").
		Where("time >= ?", now).
		Group("movie_id")

	var movies []models.Movie
	if err := db.Model(&models.Movie{}).
		Joins("LEFT JOIN (?) sc ON movies.id = sc.movie_id", subQuery).
		Order("sc.screening_count DESC NULLS LAST").
		Find(&movies).Error; err != nil {
		return nil, fmt.Errorf("failed to list movies: %w", err)
	}

	return movies, nil
}

// GetMovie fetches the screenings for a movie.
func GetMovie(name string) (*models.Movie, error) {
	db, err := models.Db()
	if err != nil {
		return nil, fmt.Errorf("failed to get database store: %w", err)
	}
	var movie models.Movie
	if err := db.Where("name = ?", name).First(&movie).Error; err != nil {
		return nil, fmt.Errorf("failed to get movie: %w", err)
	}

	// Fetch screenings for movie
	query := db.Where("movie_id = ? AND time >= ?", movie.ID, time.Now())

	movie.Screenings = make([]models.Screening, 0)
	if err := query.Order("time").Find(&movie.Screenings).Error; err != nil {
		return nil, fmt.Errorf("failed to get movie screenings: %w", err)
	}

	return &movie, nil
}
