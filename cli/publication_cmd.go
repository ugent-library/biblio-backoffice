package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/ugent-library/biblio-backoffice/models"
)

func init() {
	publicationCmd.AddCommand(publicationReindexCmd)
	rootCmd.AddCommand(publicationCmd)
}

var publicationCmd = &cobra.Command{
	Use:   "publication",
	Short: "Publication commands",
}

var publicationReindexCmd = &cobra.Command{
	Use:   "reindex",
	Short: "Reindex publications",
	RunE: func(cmd *cobra.Command, args []string) error {
		services := newServices()

		r := reindexer[*models.Publication]{
			name:             "publication",
			id:               func(p *models.Publication) string { return p.ID },
			newIndexSwitcher: services.SearchService.NewPublicationIndexSwitcher,
			newBulkIndexer:   services.SearchService.NewPublicationBulkIndexer,
			each:             services.Repo.EachPublication,
			between:          services.Repo.PublicationsBetween,
		}

		return r.run(cmd.Context(), os.Stderr)
	},
}
