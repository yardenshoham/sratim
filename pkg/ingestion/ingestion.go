package ingestion

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/yardenshoham/sratim/pkg/cinema"
)

// IngestAllScreenings ingests screenings for all cinemas.
func IngestAllScreenings(ctx context.Context, logger *slog.Logger) error {
	for _, chain := range cinema.All {
		err := cinema.ImportAllScreenings(ctx, logger, chain)
		if err != nil {
			return fmt.Errorf("failed to import screenings for chain %s: %w", chain.Name(), err)
		}
	}
	return nil
}
