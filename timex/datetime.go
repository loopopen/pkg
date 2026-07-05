package timex

import (
	"bytes"
	"strconv"
	"time"
)

type Date struct {
	time.Time
}

type DateTime struct {
	time.Time
}

func (d Date) String() string      { return formatString(d.Time, time.DateOnly) }
func (dt DateTime) String() string { return formatString(dt.Time, time.DateTime) }

func NowDate() Date         { return TimeToDate(time.Now()) }
func NowDateTime() DateTime { return TimeToDateTime(time.Now()) }

func TimeToDate(t time.Time) Date {
	if t.IsZero() {
		return Date{Time: time.Time{}}
	}
	y, m, d := t.In(time.Local).Date()
	return Date{Time: time.Date(y, m, d, 0, 0, 0, 0, time.Local)}
}

func TimeToDateTime(t time.Time) DateTime {
	if t.IsZero() {
		return DateTime{Time: time.Time{}}
	}
	return DateTime{Time: t.Truncate(time.Second).In(time.Local)}
}

func (d Date) MarshalJSON() ([]byte, error)  { return marshalJSON(d.Time, time.DateOnly) }
func (d Date) MarshalText() ([]byte, error)  { return marshalText(d.Time, time.DateOnly) }
func (d *Date) UnmarshalJSON(b []byte) error { return unmarshalJSON(&d.Time, b, time.DateOnly) }
func (d *Date) UnmarshalText(b []byte) error { return unmarshalText(&d.Time, b, time.DateOnly) }

func (dt DateTime) MarshalJSON() ([]byte, error)  { return marshalJSON(dt.Time, time.DateTime) }
func (dt DateTime) MarshalText() ([]byte, error)  { return marshalText(dt.Time, time.DateTime) }
func (dt *DateTime) UnmarshalJSON(b []byte) error { return unmarshalJSON(&dt.Time, b, time.DateTime) }
func (dt *DateTime) UnmarshalText(b []byte) error { return unmarshalText(&dt.Time, b, time.DateTime) }

func formatString(t time.Time, layout string) string {
	return t.In(time.Local).Format(layout)
}

func marshalJSON(t time.Time, layout string) ([]byte, error) {
	if t.IsZero() {
		return []byte(`""`), nil
	}
	return []byte(`"` + formatString(t, layout) + `"`), nil
}

func unmarshalJSON(t *time.Time, b []byte, layout string) error {
	if bytes.Equal(b, []byte("null")) {
		*t = time.Time{}
		return nil
	}
	s, err := strconv.Unquote(string(b))
	if err != nil {
		return err
	}
	if s == "" {
		*t = time.Time{}
		return nil
	}
	parsed, err := time.ParseInLocation(layout, s, time.Local)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

func marshalText(t time.Time, layout string) ([]byte, error) {
	if t.IsZero() {
		return []byte(""), nil
	}
	return []byte(formatString(t, layout)), nil
}

func unmarshalText(t *time.Time, text []byte, layout string) error {
	if len(text) == 0 {
		*t = time.Time{}
		return nil
	}
	parsed, err := time.ParseInLocation(layout, string(text), time.Local)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}
