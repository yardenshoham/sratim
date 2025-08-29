package cinema

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/yardenshoham/sratim/pkg/services"
)

// Chain is a cinema that provides screenings.
type Chain interface {
	GetScreenings(ctx context.Context) ([]services.ExternalScreening, error)
	Name() string
}

// ImportAllScreenings imports screenings for all theaters.
func ImportAllScreenings(ctx context.Context, logger *slog.Logger, chain Chain) error {
	logger.InfoContext(ctx, "getting screenings", "chain", chain.Name())
	screenings, err := chain.GetScreenings(ctx)
	if err != nil {
		return fmt.Errorf("failed to get screenings for chain %s: %w", chain.Name(), err)
	}
	logger.InfoContext(ctx, "importing screenings", "chain", chain.Name(), "count", len(screenings))
	err = services.ImportScreeningsForChain(screenings, chain.Name())
	if err != nil {
		return fmt.Errorf("failed to import screenings for chain %s: %w", chain.Name(), err)
	}
	return nil
}

var All map[string]Chain

func init() {
	cinemaCity := CinemaCity{}
	hotCinema := HotCinema{}
	movieland := Movieland{}
	All = map[string]Chain{
		cinemaCity.Name(): &cinemaCity,
		hotCinema.Name():  &hotCinema,
		movieland.Name():  &movieland,
	}
}
