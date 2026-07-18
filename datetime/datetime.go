package datetime

import (
	"database/sql/driver"
	"errors"
	"time"
)

type DateTime struct {
	time.Time
}

func Now() DateTime {
	return FromTime(time.Now())
}

func FromTime(t time.Time) DateTime {
	return DateTime{
		Time: t.Truncate(time.Second),
	}
}

func New(year, month, day, hour, minute, second int) DateTime {
	return DateTime{
		Time: time.Date(year, time.Month(month), day, hour, minute, second, 0, time.Local),
	}
}

func (dt *DateTime) UnmarshalBind(value string) error {
	var err error
	// 用 ParseInLocation + time.Local，与 New() 构造的 DateTime 保持同一时区基准
	// （同 date.Date 的修复：time.Parse 在 layout 不含时区指示时默认返回 UTC，
	// 非 UTC 环境下与 New()/Now() 比较会错位一个时区偏移量）。
	if dt.Time, err = time.ParseInLocation(time.DateTime, value, time.Local); err != nil {
		return err
	}
	return nil
}

func (dt DateTime) String() string {
	return dt.Time.Format(time.DateTime)
}

func (dt DateTime) Value() (driver.Value, error) {
	return dt.String(), nil
}

func (dt *DateTime) Scan(src any) error {
	t, ok := src.(time.Time)
	if ok {
		dt.Time = FromTime(t).Time
		return nil
	}
	return errors.New("invalid value, must be time.Time")
}

// MarshalText 实现 encoding.TextMarshaler，输出与 String() 一致的 yyyy-MM-dd HH:mm:ss。
// 显式实现以遮蔽内嵌 time.Time 提升的版本（RFC 3339），理由同 date.Date.MarshalText。
func (dt DateTime) MarshalText() ([]byte, error) {
	return []byte(dt.String()), nil
}

// UnmarshalText 实现 encoding.TextUnmarshaler，格式 yyyy-MM-dd HH:mm:ss，时区基准同 New()。
// 显式实现以遮蔽内嵌 time.Time 提升的版本（只认 RFC 3339），理由同 date.Date.UnmarshalText。
func (dt *DateTime) UnmarshalText(data []byte) error {
	return dt.UnmarshalBind(string(data))
}

func (dt DateTime) MarshalJSON() ([]byte, error) {
	bytes := []byte(`"` + dt.String() + `"`)
	return bytes, nil
}

func (dt *DateTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return errors.New("DateTime.UnmarshalJSON: input is not a JSON string")
	}
	data = data[len(`"`) : len(data)-len(`"`)]
	// 同 UnmarshalBind：用 ParseInLocation + time.Local 与 New() 对齐时区。
	t, err := time.ParseInLocation(time.DateTime, string(data), time.Local)
	if err != nil {
		return err
	}
	*dt = DateTime{
		Time: t,
	}
	return nil
}

func (dt DateTime) Before(other DateTime) bool {
	return dt.Time.Before(other.Time)
}

func (dt DateTime) After(other DateTime) bool {
	return dt.Time.After(other.Time)
}

func (dt DateTime) Equal(other DateTime) bool {
	return dt.Time.Equal(other.Time)
}

func (dt DateTime) Compare(other DateTime) int {
	return dt.Time.Compare(other.Time)
}

func (dt DateTime) Sub(other DateTime) time.Duration {
	return dt.Time.Sub(other.Time)
}
