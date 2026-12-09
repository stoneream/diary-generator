package logic

import (
	"reflect"
	"testing"
	"time"

	"github.com/stoneream/diary-generator/v2/data"
)

func fileWithDate(date string) data.TargetFile {
	return data.TargetFile{Metadata: data.Metadata{Date: date}}
}

func TestFindArchivableMonths(t *testing.T) {
	now := time.Date(2024, 3, 1, 9, 0, 0, 0, time.Local)

	tests := []struct {
		name  string
		files []data.TargetFile
		want  []string
	}{
		{
			name:  "no files",
			files: nil,
			want:  []string{},
		},
		{
			name: "only current month",
			files: []data.TargetFile{
				fileWithDate("2024-03-01"),
			},
			want: []string{},
		},
		{
			name: "previous month is archivable",
			files: []data.TargetFile{
				fileWithDate("2024-02-28"),
				fileWithDate("2024-02-29"),
				fileWithDate("2024-03-01"),
			},
			want: []string{"2024-02"},
		},
		{
			name: "multiple past months across years are sorted",
			files: []data.TargetFile{
				fileWithDate("2024-02-01"),
				fileWithDate("2023-12-31"),
				fileWithDate("2024-01-15"),
			},
			want: []string{"2023-12", "2024-01", "2024-02"},
		},
		{
			name: "future and invalid dates are ignored",
			files: []data.TargetFile{
				fileWithDate("2024-04-01"),
				fileWithDate(""),
				fileWithDate("2024"),
				fileWithDate("hello-world"),
				fileWithDate("2024-13-01"),
				fileWithDate("2024-01-10"),
			},
			want: []string{"2024-01"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindArchivableMonths(tt.files, now)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FindArchivableMonths() = %v, want %v", got, tt.want)
			}
		})
	}
}
