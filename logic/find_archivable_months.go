package logic

import (
	"sort"
	"time"

	"github.com/stoneream/diary-generator/v2/data"
)

// FindArchivableMonths は対象ファイルのメタデータ(date)から、
// now が属する月より前の年月(YYYY-MM)を重複なく昇順で返す。
// 当月のファイルはまだ書き途中の可能性があるため対象外とする。
// date が解釈できないファイルは無視する。
func FindArchivableMonths(files []data.TargetFile, now time.Time) []string {
	currentYM := now.Format("2006-01")

	seen := map[string]struct{}{}
	for _, file := range files {
		date := file.Metadata.Date
		if len(date) < len("2006-01") {
			continue
		}
		ym := date[:len("2006-01")]
		if _, err := time.Parse("2006-01", ym); err != nil {
			continue
		}
		if ym >= currentYM {
			continue
		}
		seen[ym] = struct{}{}
	}

	months := make([]string, 0, len(seen))
	for ym := range seen {
		months = append(months, ym)
	}
	sort.Strings(months)

	return months
}
