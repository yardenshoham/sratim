package cinema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCinemaCityTheaterIDToName(t *testing.T) {
	t.Parallel()
	cinemaCity := CinemaCity{}
	theater, err := cinemaCity.theaterIDToName(t.Context(), 1170)
	require.NoError(t, err)
	require.Equal(t, "גלילות", theater)
}

func TestCinemaCityGetScreenings(t *testing.T) {
	t.Parallel()
	cinemaCity := CinemaCity{}
	screenings, err := cinemaCity.GetScreenings(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, screenings)
	for _, screening := range screenings {
		require.NotEmpty(t, screening.Theater)
		require.NotEmpty(t, screening.Name)
		require.NotEmpty(t, screening.ImgURL)
		require.NotEmpty(t, screening.Time)
	}
}
