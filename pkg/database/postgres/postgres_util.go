package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/lib/pq"
)

const (
	PqUniqueViolationCode = "23505"
)

func IsConflict(err error) bool {
	if err == nil {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == PqUniqueViolationCode {
		return true
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == PqUniqueViolationCode {
		return true
	}

	return false
}

func GetError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == PqUniqueViolationCode {
			return fmt.Errorf("postgres error unique constraint violation: %s, detail: %s", pgErr.ConstraintName, pgErr.Message)
		}
		return fmt.Errorf("postgres error: %s", pgErr.Message)
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pgErr.Code == PqUniqueViolationCode {
			return fmt.Errorf("postgres error unique constraint violation: %s, detail: %s", pgErr.ConstraintName, pgErr.Message)
		}
		return fmt.Errorf("postgres error: %s", pqErr.Message)
	}

	return err
}

func GetConstraintName(err error) (string, error) {
	if err == nil {
		return "", nil
	}

	// Handle pgx/pgconn errors
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == PqUniqueViolationCode {
			return pgErr.ConstraintName, nil
		}
		return "", fmt.Errorf("postgres error without specific constraint: %s – %s", pgErr.Code, pgErr.Message)
	}

	// Handle pq errors
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		if pqErr.Code == PqUniqueViolationCode {
			return pqErr.Constraint, nil
		}
		return "", fmt.Errorf("postgres error without specific constraint: %s – %s", pqErr.Code, pqErr.Message)
	}

	// Return the original error if it doesn't match known types
	return "", err
}

func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}

func isTxDone(err error) bool {
	return errors.Is(err, pgx.ErrTxClosed) || errors.Is(err, sql.ErrTxDone)
}

func GetDbUrl(cfg *PostgresOptions) string {
	if cfg == nil {
		return ""
	}

	hostPort := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))
	dburl := fmt.Sprintf(
		"postgres://%s:%s@%s/%s",
		cfg.UserName,
		cfg.Password,
		hostPort,
		cfg.Database,
	)
	pgOpts := url.Values{}
	if cfg.SSLMode != nil && *cfg.SSLMode != "" {
		pgOpts["sslmode"] = []string{*cfg.SSLMode}
	}

	return dburl
}

func UUIDString(value pgtype.UUID) string {
	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		value.Bytes[0:4],
		value.Bytes[4:6],
		value.Bytes[6:8],
		value.Bytes[8:10],
		value.Bytes[10:16],
	)
}

func UUIDStrings(values []pgtype.UUID) []string {
	outputs := []string{}
	for _, value := range values {
		outputs = append(outputs, UUIDString(value))
	}
	return outputs
}

func ToUuid(value string) (pgtype.UUID, error) {
	uuid := pgtype.UUID{}
	err := uuid.Scan(value)
	return uuid, err
}

func ToTimestamp(value time.Time) (pgtype.Timestamp, error) {
	timestamp := pgtype.Timestamp{}
	err := timestamp.Scan(value)
	return timestamp, err
}

func ToNullableString(text pgtype.Text) *string {
	if text.Valid {
		return &text.String
	}
	return nil
}

func Int16ToBool(val int16) bool {
	return val > 0
}

func BoolToInt16(val bool) int16 {
	if val {
		return 1
	}
	return 0
}

func StringToText(value string) pgtype.Text {
	return pgtype.Text{
		String: value,
		Valid:  value != "",
	}
}

func StringToTime(value string) (pgtype.Time, error) {
	layout := "15:04:05"
	parsedTime, err := time.Parse(layout, value)
	if err != nil {
		return pgtype.Time{}, fmt.Errorf("Error parsing time string: %w", err)
	}

	return pgtype.Time{
		Microseconds: parsedTime.UnixMicro(),
		Valid:        value != "",
	}, nil
}

func StringPtrToTextOrDefault(s *string, current string) pgtype.Text {
	if s == nil {
		return pgtype.Text{
			String: current,
			Valid:  current != "",
		}
	}

	return pgtype.Text{
		String: *s,
		Valid:  *s != "",
	}
}

func ToBool(value bool) pgtype.Bool {
	return pgtype.Bool{
		Bool:  value,
		Valid: true,
	}
}

func ToInt(i int) pgtype.Int4 {
	return pgtype.Int4{
		Valid: true,
		Int32: int32(i),
	}
}

func ToInt64(i int64) pgtype.Int8 {
	return pgtype.Int8{
		Valid: true,
		Int64: i,
	}
}

func ToDate(date time.Time) pgtype.Date {
	return pgtype.Date{
		Time:  date,
		Valid: true,
	}
}

func ToIntPtrOrDefault(i *int, value int) pgtype.Int4 {
	if i == nil {
		return pgtype.Int4{
			Valid: true,
			Int32: int32(value),
		}
	}

	return pgtype.Int4{
		Valid: true,
		Int32: int32(*i),
	}
}

func DurationToPgInterval(d time.Duration) pgtype.Interval {
	// Convert the time.Duration to microseconds
	microseconds := d.Microseconds()

	return pgtype.Interval{
		Microseconds: microseconds,
		Valid:        true,
	}
}

func TimestampFromTime(t time.Time) pgtype.Timestamp {
	if t.IsZero() {
		return pgtype.Timestamp{}
	}

	var pgTs pgtype.Timestamp

	if err := pgTs.Scan(t); err != nil {
		panic(err)
	}

	return pgTs
}

func TimestamptzFromTime(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{}
	}

	var pgTs pgtype.Timestamptz

	if err := pgTs.Scan(t); err != nil {
		panic(err)
	}

	return pgTs
}

func ToNumeric(val any) pgtype.Numeric {
	numeric := pgtype.Numeric{}
	if err := numeric.Scan(val); err != nil {
		fmt.Println("Error conversion ", err)
		return pgtype.Numeric{
			Valid: false,
		}
	}

	return numeric
}

func ToRate(num pgtype.Numeric) int64 {
	return num.Int.Int64() / 100
}

func TimeToStr(t pgtype.Time) *string {
	if !t.Valid {
		return nil
	}

	seconds := t.Microseconds / 1e6
	minutes := seconds / 60
	hours := minutes / 60
	s := fmt.Sprintf("%02d:%02d", hours, minutes%60)
	return &s
}

func StrToTime(s *string) (pgtype.Time, error) {
	if s == nil {
		return pgtype.Time{Valid: false}, nil
	}

	var hours, minutes int
	if _, err := fmt.Sscanf(*s, "%d:%d", &hours, &minutes); err != nil {
		return pgtype.Time{Valid: false}, err
	}

	return pgtype.Time{
		Valid:        true,
		Microseconds: int64(hours*3600+minutes*60) * 1e6,
	}, nil
}
