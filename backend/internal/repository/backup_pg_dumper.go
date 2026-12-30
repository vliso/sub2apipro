package repository

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// PgDumper implements service.DBDumper using pg_dump/psql
type PgDumper struct {
	cfg            *config.DatabaseConfig
	db             *sql.DB
	commandContext func(context.Context, string, ...string) *exec.Cmd
}

// NewPgDumper creates a new PgDumper
func NewPgDumper(cfg *config.Config, db *sql.DB) service.DBDumper {
	return &PgDumper{
		cfg:            &cfg.Database,
		db:             db,
		commandContext: exec.CommandContext,
	}
}

// Dump executes pg_dump and returns a streaming reader of the output
func (d *PgDumper) Dump(ctx context.Context) (io.ReadCloser, error) {
	if d.db == nil {
		return nil, errors.New("acquire backup migration lock: nil sql db")
	}
	lockConn, err := d.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire backup migration lock connection: %w", err)
	}
	if err := pgAdvisoryLock(ctx, lockConn); err != nil {
		// Lock acquisition can fail after PostgreSQL accepted the request. Discard
		// the session because ownership is ambiguous and advisory locks are session-scoped.
		discardSQLConnection(lockConn)
		return nil, fmt.Errorf("acquire backup migration lock: %w", err)
	}
	releaseLock := func() error {
		return releaseBackupMigrationLock(lockConn)
	}

	args := []string{
		"-h", d.cfg.Host,
		"-p", fmt.Sprintf("%d", d.cfg.Port),
		"-U", d.cfg.User,
		"-d", d.cfg.DBName,
		"--no-owner",
		"--no-acl",
		"--clean",
		"--if-exists",
	}

	cmd := d.command(ctx, "pg_dump", args...)
	if d.cfg.Password != "" {
		cmd.Env = append(cmd.Environ(), "PGPASSWORD="+d.cfg.Password)
	}
	if d.cfg.SSLMode != "" {
		cmd.Env = append(cmd.Environ(), "PGSSLMODE="+d.cfg.SSLMode)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create stdout pipe: %w", err), releaseLock())
	}

	if err := cmd.Start(); err != nil {
		_ = stdout.Close()
		return nil, errors.Join(fmt.Errorf("start pg_dump: %w", err), releaseLock())
	}

	return &cmdReadCloser{ReadCloser: stdout, cmd: cmd, release: releaseLock}, nil
}

func releaseBackupMigrationLock(conn *sql.Conn) error {
	unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pgAdvisoryUnlock(unlockCtx, conn); err != nil {
		// A failed unlock must not return a possibly lock-owning session to the pool.
		discardSQLConnection(conn)
		return fmt.Errorf("release backup migration lock: %w", err)
	}
	if err := conn.Close(); err != nil {
		return fmt.Errorf("close backup migration lock connection: %w", err)
	}
	return nil
}

func discardSQLConnection(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}

func (d *PgDumper) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	if d.commandContext != nil {
		return d.commandContext(ctx, name, args...)
	}
	return exec.CommandContext(ctx, name, args...)
}

// Restore executes psql to restore from a streaming reader after validating
// that the SQL stream does not contain dangerous psql meta-commands (e.g. \!).
func (d *PgDumper) Restore(ctx context.Context, data io.Reader) error {
	args := []string{
		"-h", d.cfg.Host,
		"-p", fmt.Sprintf("%d", d.cfg.Port),
		"-U", d.cfg.User,
		"-d", d.cfg.DBName,
		"--single-transaction",
		"-v", "ON_ERROR_STOP=1",
	}

	restoreCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	safeReader := newSafePSQLRestoreReader(data, cancel)

	cmd := d.command(restoreCtx, "psql", args...)
	if d.cfg.Password != "" {
		cmd.Env = append(cmd.Environ(), "PGPASSWORD="+d.cfg.Password)
	}
	if d.cfg.SSLMode != "" {
		cmd.Env = append(cmd.Environ(), "PGSSLMODE="+d.cfg.SSLMode)
	}

	cmd.Stdin = safeReader

	output, err := cmd.CombinedOutput()
	if safetyErr := safeReader.SafetyErr(); safetyErr != nil {
		return safetyErr
	}
	if err != nil {
		return fmt.Errorf("%v: %s", err, string(output))
	}
	return nil
}

var (
	// pg_dump 17.6+/18 emits \restrict <alnum> and \unrestrict <alnum> guards;
	// all other psql backslash meta-commands outside COPY data blocks are rejected.
	safePSQLRestrictLineRe = regexp.MustCompile(`^\\(?:restrict|unrestrict)\s+[A-Za-z0-9_-]+$`)
	copyFromStdinRe        = regexp.MustCompile(`(?i)^\s*copy\s+[a-z0-9_."]+\s*(?:\([^)]*\)\s*)?from\s+stdin\b`)
	copyProgramRe          = regexp.MustCompile(`(?i)(?:^\s*copy\b[\s\S]*\b(?:from|to)\s+program\b|\b(?:from|to)\s+program\b)`)
	dollarQuoteTagRe       = regexp.MustCompile(`^\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$`)
)

const (
	maxSafePSQLStmtBufBytes   = 64 * 1024
	maxSafePSQLDollarBufBytes = 256 * 1024
)

// safePSQLRestoreReader wraps a SQL stream and blocks psql client meta-commands
// (such as \!, \i, \o, \g, \copy, \setenv) and COPY ... PROGRAM before bytes
// reach psql's stdin.
type safePSQLRestoreReader struct {
	br             *bufio.Reader
	onUnsafe       context.CancelFunc
	pending        []byte
	lineNum        int
	inCopyData     bool
	inSingleQuote  bool
	singleQuoteEsc bool
	inDoubleQuote  bool
	blockComment   int
	dollarTag      string
	dollarBuf      strings.Builder
	stmtBuf        strings.Builder
	lastBufByte    byte
	safetyErr      error
	eof            bool
}

func newSafePSQLRestoreReader(r io.Reader, onUnsafe context.CancelFunc) *safePSQLRestoreReader {
	return &safePSQLRestoreReader{
		br:       bufio.NewReaderSize(r, 64*1024),
		onUnsafe: onUnsafe,
	}
}

func (s *safePSQLRestoreReader) SafetyErr() error {
	return s.safetyErr
}

func (s *safePSQLRestoreReader) Read(p []byte) (int, error) {
	if s.safetyErr != nil {
		return 0, s.safetyErr
	}
	for len(s.pending) == 0 {
		if s.eof {
			return 0, io.EOF
		}
		line, err := s.br.ReadBytes('\n')
		if len(line) > 0 {
			s.lineNum++
			if vErr := s.inspectLine(line); vErr != nil {
				s.safetyErr = vErr
				if s.onUnsafe != nil {
					s.onUnsafe()
				}
				return 0, vErr
			}
			s.pending = line
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if vErr := s.inspectEOF(); vErr != nil {
					s.safetyErr = vErr
					if s.onUnsafe != nil {
						s.onUnsafe()
					}
					return 0, vErr
				}
				s.eof = true
				if len(s.pending) == 0 {
					return 0, io.EOF
				}
				break
			}
			return 0, err
		}
	}
	n := copy(p, s.pending)
	s.pending = s.pending[n:]
	return n, nil
}

func (s *safePSQLRestoreReader) inspectEOF() error {
	if s.stmtBuf.Len() > 0 {
		stmt := strings.TrimSpace(s.stmtBuf.String())
		s.stmtBuf.Reset()
		s.lastBufByte = 0
		if copyProgramRe.MatchString(stmt) {
			return fmt.Errorf("rejected unsafe COPY PROGRAM statement on line %d", s.lineNum)
		}
	}
	if s.dollarBuf.Len() > 0 {
		body := s.dollarBuf.String()
		s.dollarBuf.Reset()
		if copyProgramRe.MatchString(body) {
			return fmt.Errorf("rejected unsafe COPY PROGRAM inside dollar-quoted block on line %d", s.lineNum)
		}
	}
	return nil
}

func (s *safePSQLRestoreReader) appendStmtByte(ch byte) error {
	if ch == ' ' || ch == '\t' {
		if s.stmtBuf.Len() > 0 && s.lastBufByte != ' ' && s.stmtBuf.Len() < maxSafePSQLStmtBufBytes {
			_ = s.stmtBuf.WriteByte(' ')
			s.lastBufByte = ' '
		}
		return nil
	}
	if s.stmtBuf.Len() >= maxSafePSQLStmtBufBytes {
		if strings.HasPrefix(strings.ToUpper(s.stmtBuf.String()), "COPY ") {
			return fmt.Errorf("rejected oversized COPY statement on line %d", s.lineNum)
		}
		return nil
	}
	_ = s.stmtBuf.WriteByte(ch)
	s.lastBufByte = ch
	return nil
}

func (s *safePSQLRestoreReader) appendStmtString(str string) error {
	for idx := 0; idx < len(str); idx++ {
		if err := s.appendStmtByte(str[idx]); err != nil {
			return err
		}
	}
	return nil
}

func (s *safePSQLRestoreReader) appendDollarByte(ch byte) error {
	if s.dollarBuf.Len() >= maxSafePSQLDollarBufBytes {
		// Scan the full chunk before retaining the overlapping tail so an
		// attacker cannot hide COPY ... PROGRAM at the start of a >256 KiB
		// dollar-quoted body and pad it out of the buffer.
		tail := s.dollarBuf.String()
		if copyProgramRe.MatchString(tail) {
			s.dollarBuf.Reset()
			return fmt.Errorf("rejected unsafe COPY PROGRAM inside dollar-quoted block on line %d", s.lineNum)
		}
		s.dollarBuf.Reset()
		if len(tail) > 4096 {
			_, _ = s.dollarBuf.WriteString(tail[len(tail)-4096:])
		} else {
			_, _ = s.dollarBuf.WriteString(tail)
		}
	}
	_ = s.dollarBuf.WriteByte(ch)
	return nil
}

func (s *safePSQLRestoreReader) inspectLine(raw []byte) error {
	trimmedEOL := bytes.TrimRight(raw, "\r\n")
	if s.inCopyData {
		if bytes.Equal(trimmedEOL, []byte(`\.`)) {
			s.inCopyData = false
		}
		return nil
	}

	// Standalone safe pg_dump \restrict / \unrestrict directives when not inside any SQL literal/comment.
	if !s.inSingleQuote && !s.inDoubleQuote && s.blockComment == 0 && s.dollarTag == "" {
		trimmed := strings.TrimSpace(string(trimmedEOL))
		if safePSQLRestrictLineRe.MatchString(trimmed) {
			return nil
		}
	}

	line := string(trimmedEOL)
	i := 0
	for i < len(line) {
		if s.blockComment > 0 {
			if i+1 < len(line) && line[i] == '/' && line[i+1] == '*' {
				s.blockComment++
				i += 2
				continue
			}
			if i+1 < len(line) && line[i] == '*' && line[i+1] == '/' {
				s.blockComment--
				i += 2
				continue
			}
			i++
			continue
		}

		if s.dollarTag != "" {
			if strings.HasPrefix(line[i:], s.dollarTag) {
				if copyProgramRe.MatchString(s.dollarBuf.String()) {
					return fmt.Errorf("rejected unsafe COPY PROGRAM inside dollar-quoted block on line %d", s.lineNum)
				}
				s.dollarBuf.Reset()
				i += len(s.dollarTag)
				s.dollarTag = ""
				continue
			}
			if err := s.appendDollarByte(line[i]); err != nil {
				return err
			}
			i++
			continue
		}

		if s.inSingleQuote {
			if s.singleQuoteEsc && line[i] == '\\' && i+1 < len(line) {
				i += 2
				continue
			}
			if line[i] == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i += 2
					continue
				}
				s.inSingleQuote = false
				s.singleQuoteEsc = false
			}
			i++
			continue
		}

		if s.inDoubleQuote {
			if line[i] == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					i += 2
					continue
				}
				s.inDoubleQuote = false
			}
			i++
			continue
		}

		// Outside literals and comments:
		if i+1 < len(line) && line[i] == '-' && line[i+1] == '-' {
			break // rest of line is a SQL line comment
		}
		if i+1 < len(line) && line[i] == '/' && line[i+1] == '*' {
			s.blockComment = 1
			i += 2
			continue
		}
		if line[i] == '\\' {
			return fmt.Errorf("rejected unsafe psql meta-command on line %d", s.lineNum)
		}
		if (line[i] == 'E' || line[i] == 'e') && i+1 < len(line) && line[i+1] == '\'' {
			s.inSingleQuote = true
			s.singleQuoteEsc = true
			if err := s.appendStmtString("''"); err != nil {
				return err
			}
			i += 2
			continue
		}
		if line[i] == '\'' {
			s.inSingleQuote = true
			s.singleQuoteEsc = false
			if err := s.appendStmtString("''"); err != nil {
				return err
			}
			i++
			continue
		}
		if line[i] == '"' {
			s.inDoubleQuote = true
			if err := s.appendStmtString(`"_"`); err != nil {
				return err
			}
			i++
			continue
		}
		if line[i] == '$' {
			if tag := dollarQuoteTagRe.FindString(line[i:]); tag != "" {
				s.dollarTag = tag
				s.dollarBuf.Reset()
				i += len(tag)
				continue
			}
		}

		ch := line[i]
		if ch == ';' {
			stmt := strings.TrimSpace(s.stmtBuf.String())
			s.stmtBuf.Reset()
			s.lastBufByte = 0
			if copyProgramRe.MatchString(stmt) {
				return fmt.Errorf("rejected unsafe COPY PROGRAM statement on line %d", s.lineNum)
			}
			if copyFromStdinRe.MatchString(stmt) {
				rest := strings.TrimSpace(line[i+1:])
				if rest != "" && !strings.HasPrefix(rest, "--") {
					return fmt.Errorf("rejected trailing tokens after COPY FROM STDIN on line %d", s.lineNum)
				}
				s.inCopyData = true
				return nil
			}
		} else {
			if err := s.appendStmtByte(ch); err != nil {
				return err
			}
		}
		i++
	}
	if s.dollarTag != "" {
		if err := s.appendDollarByte(' '); err != nil {
			return err
		}
		if copyProgramRe.MatchString(s.dollarBuf.String()) {
			return fmt.Errorf("rejected unsafe COPY PROGRAM inside dollar-quoted block on line %d", s.lineNum)
		}
	}
	if !s.inSingleQuote && !s.inDoubleQuote && s.blockComment == 0 && s.dollarTag == "" {
		if err := s.appendStmtByte(' '); err != nil {
			return err
		}
	}
	return nil
}

// cmdReadCloser wraps a command stdout pipe and waits for the process on Close
type cmdReadCloser struct {
	io.ReadCloser
	cmd       *exec.Cmd
	release   func() error
	closeOnce sync.Once
	closeErr  error
}

func (c *cmdReadCloser) Close() error {
	c.closeOnce.Do(func() {
		var closeErrs []error
		if err := c.ReadCloser.Close(); err != nil {
			closeErrs = append(closeErrs, fmt.Errorf("close pg_dump stdout: %w", err))
		}
		if err := c.cmd.Wait(); err != nil {
			closeErrs = append(closeErrs, fmt.Errorf("pg_dump exited with error: %w", err))
		}
		if c.release != nil {
			if err := c.release(); err != nil {
				closeErrs = append(closeErrs, err)
			}
		}
		c.closeErr = errors.Join(closeErrs...)
	})
	return c.closeErr
}
