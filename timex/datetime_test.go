package timex

import (
	"reflect"
	"testing"
	"time"
)

var _time = time.Date(2026, 7, 1, 1, 1, 1, 1, time.Local)
var _now = time.Now()

func TestDate_MarshalJSON(t *testing.T) {
	type fields struct {
		Time time.Time
	}
	tests := []struct {
		name    string
		fields  fields
		want    []byte
		wantErr bool
	}{
		{
			name:    "zero",
			fields:  fields{Time: time.Time{}},
			want:    []byte(`""`),
			wantErr: false,
		},
		{
			name:    "normal",
			fields:  fields{Time: _time},
			want:    []byte(`"2026-07-01"`),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Date{
				Time: tt.fields.Time,
			}
			got, err := d.MarshalJSON()
			if (err != nil) != tt.wantErr {
				t.Errorf("Date.MarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Date.MarshalJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_UnmarshalJSON(t *testing.T) {
	type fields struct {
		Time time.Time
	}
	type args struct {
		b []byte
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:    "null",
			fields:  fields{Time: time.Time{}},
			args:    args{b: []byte("null")},
			wantErr: false,
		},
		{
			name:    "empty",
			fields:  fields{Time: time.Time{}},
			args:    args{b: []byte(`""`)},
			wantErr: false,
		},
		{
			name:    "normal-2026-07-01",
			fields:  fields{Time: time.Time{}},
			args:    args{b: []byte(`"2026-07-01"`)},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Date{
				Time: tt.fields.Time,
			}
			if err := d.UnmarshalJSON(tt.args.b); (err != nil) != tt.wantErr {
				t.Errorf("Date.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.name == "null" && !d.IsZero() {
				t.Error("zero time expected, but not")
			}
			if tt.name == "empty" && !d.IsZero() {
				t.Error("zero time expected, but not")
			}
			if tt.name == "normal" {
				a, _ := time.ParseInLocation(time.DateOnly, "2026-07-01", time.Local)
				if !d.Equal(a) {
					t.Error(`"2026-07-01" expected, but not`)
				}
			}
		})
	}
}

func TestDate_MarshalText(t *testing.T) {
	type fields struct {
		Time time.Time
	}
	tests := []struct {
		name    string
		fields  fields
		want    []byte
		wantErr bool
	}{
		{
			name:    "zero",
			fields:  fields{Time: time.Time{}},
			want:    []byte(""),
			wantErr: false,
		},
		{
			name:    "normal",
			fields:  fields{Time: _time},
			want:    []byte("2026-07-01"),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Date{
				Time: tt.fields.Time,
			}
			got, err := d.MarshalText()
			if (err != nil) != tt.wantErr {
				t.Errorf("Date.MarshalText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Date.MarshalText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_UnmarshalText(t *testing.T) {
	type fields struct {
		Time time.Time
	}
	type args struct {
		text []byte
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:    "empty",
			fields:  fields{Time: time.Time{}},
			args:    args{text: []byte("")},
			wantErr: false,
		},
		{
			name:    "normal-2026-07-01",
			fields:  fields{Time: time.Time{}},
			args:    args{text: []byte("2026-07-01")},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Date{
				Time: tt.fields.Time,
			}
			if err := d.UnmarshalText(tt.args.text); (err != nil) != tt.wantErr {
				t.Errorf("Date.UnmarshalText() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.name == "empty" && !d.IsZero() {
				t.Error("zero time expected, but not")
			}
			if tt.name == "normal" {
				a, _ := time.ParseInLocation(time.DateOnly, "2026-07-01", time.Local)
				if !d.Equal(a) {
					t.Error(`"2026-07-01" expected, but not`)
				}
			}
		})
	}
}

func TestNowDate(t *testing.T) {
	tests := []struct {
		name string
		want Date
	}{
		{
			name: "now",
			want: Date{Time: time.Date(_now.Year(), _now.Month(), _now.Day(), 0, 0, 0, 0, time.Local)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NowDate(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NowDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTimeToDate(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		t    time.Time
		want Date
	}{
		{
			name: "utc",
			t:    _time.UTC(),
			want: TimeToDate(_time),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TimeToDate(tt.t)
			if !got.Equal(tt.want.Time) {
				t.Errorf("TimeToDate() = %v, want %v", got, tt.want)
			}
		})
	}
}
