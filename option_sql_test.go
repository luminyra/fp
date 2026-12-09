package fp_test

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/luminyra/fp"
)

type upperCode string

func (c *upperCode) Scan(src any) error {
	if src == "input" {
		*c = "INPUT"
		return nil
	}
	return errors.New("unexpected code")
}

var errCode = errors.New("invalid code")

func (c upperCode) Value() (driver.Value, error) {
	if c == "INPUT" {
		return "input", nil
	}
	return nil, errCode
}

func checkSQLValue[T comparable](t *testing.T, src any, want T, bound driver.Value) {
	t.Helper()
	var option fp.Option[T]
	var scanner sql.Scanner = &option
	if err := scanner.Scan(src); err != nil || option != fp.Some(want) {
		t.Fatalf("Scan(%v) = %v, %v", src, option, err)
	}
	var valuer driver.Valuer = option
	if got, err := valuer.Value(); err != nil || got != bound {
		t.Fatalf("Value() = %v, %v, want %v", got, err, bound)
	}
	if err := scanner.Scan(nil); err != nil || !option.IsNone() {
		t.Fatalf("Scan(NULL) = %v, %v", option, err)
	}
	if got, err := option.Value(); err != nil || got != nil {
		t.Fatalf("Value() on None = %v, %v", got, err)
	}
}

func TestOptionDatabaseSQL(t *testing.T) {
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	id := uuid.MustParse("019b05ab-0000-7000-8000-000000000001")
	checkSQLValue(t, []byte("42"), int64(42), int64(42))
	checkSQLValue(t, []byte("Ada"), "Ada", "Ada")
	checkSQLValue(t, now, now, now)
	checkSQLValue(t, id.String(), id, id.String())
	checkSQLValue(t, id[:], id, id.String())
	checkSQLValue(t, "input", upperCode("INPUT"), "input")

	value := fp.Some(int64(5))
	if err := value.Scan("not an integer"); err == nil || value != fp.Some(int64(5)) {
		t.Fatalf("failed Scan changed Option to %v, error %v", value, err)
	}
	if _, err := fp.Some(upperCode("bad")).Value(); !errors.Is(err, errCode) {
		t.Fatalf("Valuer error = %v", err)
	}
	if _, err := fp.Some([]int{1}).Value(); err == nil {
		t.Fatal("unsupported parameter was accepted")
	}
}
