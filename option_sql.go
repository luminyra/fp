package fp

import (
	"database/sql"
	"database/sql/driver"
)

// Scan implements [sql.Scanner]. It stores NULL as None and converts other
// values to T using the same rules as Rows.Scan.
func (o *Option[T]) Scan(src any) error {
	if src == nil {
		*o = None[T]()
		return nil
	}
	var value T
	if err := sql.ConvertAssign(driver.ScanContext{}, &value, src); err != nil {
		return err
	}
	*o = Some(value)
	return nil
}

// Value implements [driver.Valuer]. None is NULL. Some uses the standard
// driver parameter converter, which calls Value on values implementing Valuer.
func (o Option[T]) Value() (driver.Value, error) {
	if o.IsNone() {
		return nil, nil
	}
	return driver.DefaultParameterConverter.ConvertValue(o.value)
}
