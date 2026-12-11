package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/ugent-library/biblio-backoffice/models"
)

func init() {
	datasetCmd.AddCommand(datasetReindexCmd)
	rootCmd.AddCommand(datasetCmd)
}

var datasetCmd = &cobra.Command{
	Use:   "dataset",
	Short: "Dataset commands",
}

var datasetReindexCmd = &cobra.Command{
	Use:   "reindex",
	Short: "Reindex datasets",
	RunE: func(cmd *cobra.Command, args []string) error {
		services := newServices()

		r := reindexer[*models.Dataset]{
			name:             "dataset",
			id:               func(d *models.Dataset) string { return d.ID },
			newIndexSwitcher: services.SearchService.NewDatasetIndexSwitcher,
			newBulkIndexer:   services.SearchService.NewDatasetBulkIndexer,
			each:             services.Repo.EachDataset,
			between:          services.Repo.DatasetsBetween,
		}

		return r.run(cmd.Context(), os.Stderr)
	},
}
