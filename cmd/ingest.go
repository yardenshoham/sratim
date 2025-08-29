package cmd

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"
	"github.com/yardenshoham/sratim/pkg/ingestion"
)

func newIngestCmd() *cobra.Command {
	var ingestCmd = &cobra.Command{
		Use:     "ingest",
		Short:   "Ingest screenings for all cinemas",
		Example: "sratim ingest",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := slog.New(slog.NewTextHandler(cmd.OutOrStdout(), nil))
			err := ingestion.IngestAllScreenings(cmd.Context(), logger)
			if err != nil {
				return fmt.Errorf("failed to ingest screenings: %w", err)
			}
			return nil
		},
	}
	return ingestCmd
}
