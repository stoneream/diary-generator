package archive

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/stoneream/diary-generator/v2/logic"
)

// AutoArchiveCmd は Now が属する月より前の日記をすべて月ごとにアーカイブする。
// 月が変わった後の最初の実行(主に init 時)で前月分がアーカイブされることを想定している。
type AutoArchiveCmd struct {
	Now time.Time
}

func (p *AutoArchiveCmd) Execute() error {
	currentDir, err := os.Getwd()
	if err != nil {
		return err
	}

	currentDirName := filepath.Base(currentDir)
	markdownFiles, err := logic.GetTargetMarkdownFiles(currentDirName)
	if err != nil {
		return err
	}

	months := logic.FindArchivableMonths(markdownFiles, p.Now)
	if len(months) == 0 {
		log.Println("Auto archive: nothing to archive.")
		return nil
	}

	for i, ym := range months {
		log.Printf("Auto archive: %s", ym)
		cmd := ArchiveCmd{
			TargetYM: ym,
			// assets はどの月のものか判別できないため、最も新しい月にまとめて移動する
			SkipAssets: i != len(months)-1,
		}
		if err := cmd.Execute(); err != nil {
			return err
		}
	}

	return nil
}
