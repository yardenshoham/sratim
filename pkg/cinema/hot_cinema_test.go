package cinema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHotCinemaTheaterIDToName(t *testing.T) {
	t.Parallel()
	hotCinema := HotCinema{}
	theater, err := hotCinema.theaterIDToName(t.Context(), 16)
	require.NoError(t, err)
	require.Equal(t, "כפר סבא", theater)
}

func TestHotCinemaGetScreenings(t *testing.T) {
	t.Parallel()
	hotCinema := HotCinema{}
	screenings, err := hotCinema.GetScreenings(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, screenings)
	for _, screening := range screenings {
		require.NotEmpty(t, screening.Theater)
		require.NotEmpty(t, screening.Name)
		require.NotEmpty(t, screening.Time)
	}
}
