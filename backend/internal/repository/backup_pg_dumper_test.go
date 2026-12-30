package repository

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func newTestPgDumper(t *testing.T, commandContext func(context.Context, string, ...string) *exec.Cmd) (*PgDumper, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return &PgDumper{
		cfg: &config.DatabaseConfig{
			Host:     "db.example.test",
			Port:     5432,
			User:     "sub2api",
			Password: "secret",
			DBName:   "sub2api",
			SSLMode:  "require",
		},
		db:             db,
		commandContext: commandContext,
	}, mock
}

func expectBackupMigrationLock(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT pg_try_advisory_lock($1)")).
		WithArgs(migrationsAdvisoryLockID).
		WillReturnRows(sqlmock.NewRows([]string{"pg_try_advisory_lock"}).AddRow(true))
}

func expectBackupMigrationUnlock(mock sqlmock.Sqlmock) {
	mock.ExpectExec(regexp.QuoteMeta("SELECT pg_advisory_unlock($1)")).
		WithArgs(migrationsAdvisoryLockID).
		WillReturnResult(sqlmock.NewResult(0, 1))
}

func TestPgDumperHoldsMigrationLockThroughReaderClose(t *testing.T) {
	var mock sqlmock.Sqlmock
	commandCreated := false
	dumper, createdMock := newTestPgDumper(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		commandCreated = true
		require.Equal(t, "pg_dump", name)
		require.Contains(t, args, "--clean")
		require.NoError(t, mock.ExpectationsWereMet(), "migration lock must be acquired before pg_dump is created")
		return backupTestProcess(ctx, "dump")
	})
	mock = createdMock
	expectBackupMigrationLock(mock)

	reader, err := dumper.Dump(context.Background())
	require.NoError(t, err)
	require.True(t, commandCreated)
	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, "backup-data", string(data))

	expectBackupMigrationUnlock(mock)
	require.Error(t, mock.ExpectationsWereMet(), "migration lock was released before the reader closed")
	require.NoError(t, reader.Close())
	require.NoError(t, mock.ExpectationsWereMet())
	require.NoError(t, reader.Close(), "reader close must be idempotent")
}

func TestPgDumperReleasesMigrationLockWhenStdoutPipeSetupFails(t *testing.T) {
	dumper, mock := newTestPgDumper(t, func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		cmd := backupTestProcess(ctx, "noop")
		cmd.Stdout = io.Discard
		return cmd
	})
	expectBackupMigrationLock(mock)
	expectBackupMigrationUnlock(mock)

	reader, err := dumper.Dump(context.Background())
	require.Nil(t, reader)
	require.ErrorContains(t, err, "create stdout pipe")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPgDumperReleasesMigrationLockWhenProcessStartFails(t *testing.T) {
	dumper, mock := newTestPgDumper(t, func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "/path/that/does/not/exist/pg_dump")
	})
	expectBackupMigrationLock(mock)
	expectBackupMigrationUnlock(mock)

	reader, err := dumper.Dump(context.Background())
	require.Nil(t, reader)
	require.ErrorContains(t, err, "start pg_dump")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPgDumperReleasesMigrationLockWhenProcessFails(t *testing.T) {
	dumper, mock := newTestPgDumper(t, func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return backupTestProcess(ctx, "partial")
	})
	expectBackupMigrationLock(mock)

	reader, err := dumper.Dump(context.Background())
	require.NoError(t, err)
	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, "partial-backup", string(data))
	expectBackupMigrationUnlock(mock)
	require.ErrorContains(t, reader.Close(), "pg_dump exited with error")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPgDumperReportsUnlockFailureAndDiscardsConnection(t *testing.T) {
	dumper, mock := newTestPgDumper(t, func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return backupTestProcess(ctx, "dump")
	})
	expectBackupMigrationLock(mock)

	reader, err := dumper.Dump(context.Background())
	require.NoError(t, err)
	_, err = io.ReadAll(reader)
	require.NoError(t, err)
	mock.ExpectExec(regexp.QuoteMeta("SELECT pg_advisory_unlock($1)")).
		WithArgs(migrationsAdvisoryLockID).
		WillReturnError(errors.New("unlock unavailable"))
	require.ErrorContains(t, reader.Close(), "release backup migration lock")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPgDumperDoesNotStartProcessWhenMigrationLockFails(t *testing.T) {
	commandCreated := false
	dumper, mock := newTestPgDumper(t, func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		commandCreated = true
		return backupTestProcess(ctx, "noop")
	})
	mock.ExpectQuery(regexp.QuoteMeta("SELECT pg_try_advisory_lock($1)")).
		WithArgs(migrationsAdvisoryLockID).
		WillReturnError(errors.New("database unavailable"))

	reader, err := dumper.Dump(context.Background())
	require.Nil(t, reader)
	require.ErrorContains(t, err, "acquire backup migration lock")
	require.False(t, commandCreated)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPgDumperRejectsNilDatabase(t *testing.T) {
	dumper := &PgDumper{cfg: &config.DatabaseConfig{}}
	reader, err := dumper.Dump(context.Background())
	require.Nil(t, reader)
	require.ErrorContains(t, err, "nil sql db")
}

func TestSafePSQLRestoreReader_AllowsValidDumpAndBlocksMetaCommands(t *testing.T) {
	validDump := strings.Join([]string{
		`\restrict abc_123-XYZ`,
		`-- comment with \! should be ignored`,
		`SET client_encoding = 'UTF8';`,
		`CREATE FUNCTION f() RETURNS text AS $$ BEGIN RETURN '\! inside dollar quote'; END; $$ LANGUAGE plpgsql;`,
		`INSERT INTO notes VALUES ('literal \! string', E'escaped \' \! quote');`,
		`COPY public.notes (id, body) FROM stdin;`,
		`1	\! inside copy data is safe`,
		`\.`,
		`\unrestrict abc_123-XYZ`,
		``,
	}, "\n")

	canceled := false
	r := newSafePSQLRestoreReader(strings.NewReader(validDump), func() { canceled = true })
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	require.False(t, canceled)
	require.Equal(t, validDump, string(out))

	dangerousCases := []struct {
		name string
		sql  string
	}{
		{name: "standalone shell escape", sql: "SELECT 1;\n\\! id\n"},
		{name: "inline shell escape after semicolon", sql: "SELECT 1; \\! touch /tmp/pwned\n"},
		{name: "include local file", sql: "\\i /etc/passwd\n"},
		{name: "pipe query output to shell", sql: "SELECT 1 \\g |sh\n"},
		{name: "copy from program sql", sql: "COPY t FROM PROGRAM 'id';\n"},
		{name: "psql copy meta command", sql: "\\copy t from program 'id'\n"},
		{name: "malicious restrict with extra args", sql: "\\restrict abc; \\! id\n"},
		{name: "unanchored select copy from stdin spoofing", sql: "SELECT copy FROM stdin;\n\\! id\n\\.\n"},
		{name: "trailing meta command after copy from stdin semicolon", sql: "COPY public.t (a) FROM stdin; \\! id\n\\.\n"},
		{name: "whitespace padded copy from program over 4096 bytes", sql: strings.Repeat(" ", 4200) + "COPY t FROM PROGRAM 'id';\n"},
		{name: "oversized copy statement rejected", sql: "COPY " + strings.Repeat("a", 70000) + " FROM stdin;\n"},
		{name: "dollar quoted execute copy from program", sql: "DO $$ BEGIN EXECUTE 'COPY t FROM PROGRAM ''id'''; END $$;\n"},
		{name: "oversized 300KiB dollar quoted copy from program at start", sql: "DO $$ BEGIN EXECUTE 'COPY t FROM PROGRAM ''id'''; /* " + strings.Repeat("x", 300*1024) + " */ END $$;\n"},
		{name: "copy from program without trailing semicolon at EOF", sql: "COPY t FROM PROGRAM 'id'"},
	}

	for _, tc := range dangerousCases {
		t.Run(tc.name, func(t *testing.T) {
			calledCancel := false
			sr := newSafePSQLRestoreReader(strings.NewReader(tc.sql), func() { calledCancel = true })
			_, readErr := io.ReadAll(sr)
			require.Error(t, readErr)
			require.True(t, calledCancel, "unsafe stream must immediately cancel psql context")
			require.NotNil(t, sr.SafetyErr())
		})
	}

	// Double-quoted schema/table in COPY FROM stdin must still be accepted cleanly.
	quotedCopy := "COPY \"public\".\"notes\" (\"id\", \"body\") FROM stdin;\n1\t\\! literal data\n\\.\n"
	sr := newSafePSQLRestoreReader(strings.NewReader(quotedCopy), nil)
	outQuoted, errQuoted := io.ReadAll(sr)
	require.NoError(t, errQuoted)
	require.Equal(t, quotedCopy, string(outQuoted))
}

// Reuse the test executable so these tests exercise real pipes and exit codes
// on Windows and Unix without requiring a shell or installed PostgreSQL tools.
func backupTestProcess(ctx context.Context, mode string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPgDumperChildProcess$") //nolint:gosec // G702: 测试辅助函数仅重跑当前测试二进制自身且参数固定，无外部命令注入风险
	cmd.Env = append(os.Environ(), "VSVE_TEST_PG_CHILD="+mode)
	return cmd
}

func TestPgDumperChildProcess(t *testing.T) {
	switch os.Getenv("VSVE_TEST_PG_CHILD") {
	case "dump":
		_, _ = io.WriteString(os.Stdout, "backup-data")
	case "partial":
		_, _ = io.WriteString(os.Stdout, "partial-backup")
		os.Exit(7)
	case "restore":
		body, err := io.ReadAll(os.Stdin)
		if err != nil || string(body) != "INSERT INTO broken VALUES (1);" {
			os.Exit(2)
		}
		_, _ = io.WriteString(os.Stderr, "SQL failure")
		os.Exit(3)
	case "noop":
	default:
		return
	}
	os.Exit(0)
}

func TestPgDumperRestoreStopsOnSQLFailure(t *testing.T) {
	dumper, _ := newTestPgDumper(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		require.Equal(t, "psql", name)
		require.Contains(t, args, "--single-transaction")
		require.Contains(t, strings.Join(args, " "), "-v ON_ERROR_STOP=1")
		return backupTestProcess(ctx, "restore")
	})
	err := dumper.Restore(context.Background(), strings.NewReader("INSERT INTO broken VALUES (1);"))
	require.ErrorContains(t, err, "SQL failure")
}
