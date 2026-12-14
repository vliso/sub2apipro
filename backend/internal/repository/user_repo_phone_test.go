package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestSetPhoneRequiresOneUpdatedUser(t *testing.T) {
	for _, count := range []int64{0, 1} {
		db, mock := newSQLMock(t)
		repo := newUserRepositoryWithSQL(nil, db)
		mock.ExpectExec("UPDATE users SET phone").WithArgs("13800138000", int64(7)).WillReturnResult(sqlmock.NewResult(0, count))
		err := repo.SetPhone(context.Background(), 7, "13800138000")
		if count == 0 {
			require.ErrorIs(t, err, service.ErrUserNotFound)
		} else {
			require.NoError(t, err)
		}
		require.NoError(t, mock.ExpectationsWereMet())
	}
}
func TestSetPhonePropagatesPersistenceFailure(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUserRepositoryWithSQL(nil, db)
	failure := errors.New("write failed")
	mock.ExpectExec("UPDATE users SET phone").WithArgs("13800138000", int64(7)).WillReturnError(failure)
	require.ErrorIs(t, repo.SetPhone(context.Background(), 7, "13800138000"), failure)
	require.NoError(t, mock.ExpectationsWereMet())
	require.Empty(t, normalizeEmailAuthIdentitySubject("phone_13800138000"+service.PhoneSyntheticEmailDomain))
}
