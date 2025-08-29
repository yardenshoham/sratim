package cinema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMovielandGetScreenings(t *testing.T) {
	t.Parallel()
	movieland := Movieland{}
	screenings, err := movieland.GetScreenings(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, screenings)
	for _, screening := range screenings {
		require.NotEmpty(t, screening.Theater)
		require.NotEmpty(t, screening.Name)
		require.NotEmpty(t, screening.ImgURL)
		require.NotEmpty(t, screening.Time)
	}
}
