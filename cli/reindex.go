package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/ugent-library/biblio-backoffice/backends"
)

// reindexer describes how to reindex one type of record.
type reindexer[T any] struct {
	// name of the record type, used in messages (e.g. "publication")
	name string
	// returns the id of a record, used in messages
	id func(T) string
	// creates a switcher that indexes into a new index and switches the alias to it
	newIndexSwitcher func(backends.BulkIndexerConfig) (backends.IndexSwitcher[T], error)
	// creates a bulk indexer that indexes into the current index (alias)
	newBulkIndexer func(backends.BulkIndexerConfig) (backends.BulkIndexer[T], error)
	// iterates over all current records
	each func(func(T) bool) error
	// iterates over the records that changed between two times
	between func(time.Time, time.Time, func(T) bool) error
}

// run reindexes all records into a new index, switches the alias to it and
// then indexes the records that changed in the meantime, until no more
// changes are found. Progress and per-record errors are written to out.
func (r reindexer[T]) run(ctx context.Context, out io.Writer) error {
	bulkCfg := backends.BulkIndexerConfig{
		OnError: func(err error) {
			fmt.Fprintf(out, "failed to index %s: %s\n", r.name, err)
		},
		OnIndexError: func(id string, err error) {
			fmt.Fprintf(out, "failed to index %s %s: %s\n", r.name, id, err)
		},
	}

	// reindex all records into new index
	switcher, err := r.newIndexSwitcher(bulkCfg)
	if err != nil {
		return fmt.Errorf("failed to create index switcher: %w", err)
	}

	startTime := time.Now()
	passStart := startTime
	nIndexed := 0

	err = r.each(func(t T) bool {
		if err := switcher.Index(ctx, t); err != nil {
			fmt.Fprintf(out, "failed to index %s %s: %s\n", r.name, r.id(t), err)
		}
		nIndexed++
		reportProgress(out, nIndexed, passStart)
		return true
	})
	if err != nil {
		return fmt.Errorf("failed to index %ss: %w", r.name, err)
	}

	fmt.Fprintf(out, "indexed %d %ss\n", nIndexed, r.name)

	// switch alias to new index
	if err := switcher.Switch(ctx); err != nil {
		return fmt.Errorf("failed to switch index: %w", err)
	}
	fmt.Fprintln(out, "switched index")

	// index what we missed during reindexing
	// redo till we found no more updates.
	// Each pass uses its own indexer that is closed (and thus fully
	// flushed) before the next pass starts, so that an older version
	// of a record can never overwrite a newer one.
	endTime := time.Now()
	for {
		nIndexed = 0
		passStart = time.Now()

		indexer, err := r.newBulkIndexer(bulkCfg)
		if err != nil {
			return fmt.Errorf("failed to start an indexer: %w", err)
		}

		err = r.between(startTime, endTime, func(t T) bool {
			if nIndexed == 0 {
				fmt.Fprintf(out,
					"indexing changes from %s till %s\n",
					startTime.Format("2006-01-02 15:04:05"),
					endTime.Format("2006-01-02 15:04:05"),
				)
			}

			if err := indexer.Index(ctx, t); err != nil {
				fmt.Fprintf(out, "failed to index %s %s: %s\n", r.name, r.id(t), err)
			}
			nIndexed++
			reportProgress(out, nIndexed, passStart)
			return true
		})

		if cerr := indexer.Close(ctx); cerr != nil {
			return fmt.Errorf("failed to flush indexer: %w", cerr)
		}
		if err != nil {
			return fmt.Errorf("failed to index changes: %w", err)
		}

		if nIndexed == 0 {
			break
		}

		fmt.Fprintf(out, "indexed %d %ss\n", nIndexed, r.name)

		startTime = endTime
		endTime = time.Now()
	}

	return nil
}

// reportProgress prints the number of indexed records and the indexing rate
// since the given start time, every 200 records.
func reportProgress(out io.Writer, n int, since time.Time) {
	if n%200 != 0 {
		return
	}
	if secs := time.Since(since).Seconds(); secs > 0 {
		fmt.Fprintf(out, "added %9d (%d/sec)\n", n, int(float64(n)/secs))
	}
}
