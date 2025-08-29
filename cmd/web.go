package cmd

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/spf13/cobra"
	"github.com/yardenshoham/sratim/pkg/ingestion"
	"github.com/yardenshoham/sratim/pkg/web"
)

func newWebCmd() *cobra.Command {
	var webCmd = &cobra.Command{
		Use:     "web",
		Short:   "Start the web server and handle background ingestion",
		Example: "sratim web",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := slog.New(slog.NewTextHandler(cmd.OutOrStdout(), nil))

			// Start background ingestion every 6 hours
			go func() {
				ticker := time.NewTicker(6 * time.Hour)
				defer ticker.Stop()

				// Run ingestion immediately on startup
				if err := ingestion.IngestAllScreenings(cmd.Context(), logger); err != nil {
					logger.ErrorContext(cmd.Context(), "failed to ingest screenings on startup", "error", err)
				}

				// Run ingestion every 6 hours
				for {
					select {
					case <-ticker.C:
						if err := ingestion.IngestAllScreenings(cmd.Context(), logger); err != nil {
							logger.ErrorContext(cmd.Context(), "failed to ingest screenings", "error", err)
						}
					case <-cmd.Context().Done():
						return
					}
				}
			}()

			err := web.StartServer(cmd.Context(), logger)
			if err != nil {
				return fmt.Errorf("failed to start web server: %w", err)
			}
			return nil
		},
	}
	return webCmd
}
