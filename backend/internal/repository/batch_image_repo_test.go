//go:build unit

package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBatchImageRepository_DownloadLimit(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := NewBatchImageRepository(db)
	const status = service.BatchImageItemStatusSuccess
	expectLimit := func(limit int) {
		mock.ExpectQuery(`ORDER BY id ASC LIMIT \$3 OFFSET \$4`).
			WithArgs("batch", status, limit, 0).
			WillReturnRows(sqlmock.NewRows([]string{"id"})).
			RowsWillBeClosed()
	}
	for _, limit := range []int{500, 501, 502} {
		expectLimit(limit)
		_, err := repo.ListBatchImageItemsForDownload(context.Background(), "batch", status, limit)
		require.NoError(t, err)
	}
	expectLimit(100)
	_, err = repo.ListBatchImageItems(context.Background(), "batch", service.BatchImageItemFilter{Status: status, Limit: 501})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
