package main

import (
	"log"
	"os"
	"time"

	"github.com/stoneream/diary-generator/v2/cmd/archive"
	"github.com/stoneream/diary-generator/v2/cmd/initialize"
	"github.com/stoneream/diary-generator/v2/cmd/summary"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:    "diary-generator",
		Usage:   "diary-generator [init | archive | summary]",
		Version: Version,
		Flags:   []cli.Flag{},
		Commands: []*cli.Command{
			{
				Name:    "init",
				Aliases: []string{"i"},
				Usage:   "Initialize a diary (and archive diaries of past months)",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "no-auto-archive",
						Usage: "do not archive diaries of past months automatically",
					},
				},
				Action: func(c *cli.Context) error {
					now := time.Now()

					// 月が変わってから最初の init で前月以前の日記をアーカイブする
					if !c.Bool("no-auto-archive") {
						archiveCmd := archive.AutoArchiveCmd{
							Now: now,
						}
						if err := archiveCmd.Execute(); err != nil {
							return err
						}
					}

					cmd := initialize.InitializeCmd{
						Now: now,
					}
					return cmd.Execute()
				},
			},
			{
				Name:    "archive",
				Aliases: []string{"a"},
				Usage:   "Archive a diary",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "target-ym",
						Usage: "target year and month (e.g. 2024-01). if omitted, all months before the current month are archived",
					},
				},
				Action: func(c *cli.Context) error {
					targetYM := c.String("target-ym")

					if targetYM == "" {
						cmd := archive.AutoArchiveCmd{
							Now: time.Now(),
						}
						return cmd.Execute()
					}

					cmd := archive.ArchiveCmd{
						TargetYM: targetYM,
					}

					return cmd.Execute()
				},
			},
			{
				Name:    "summary",
				Aliases: []string{"s"},
				Usage:   "Create a summary",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "target-prefix",
						Usage: "target prefix (diary_, default: current directory name)",
					},
				},
				Action: func(c *cli.Context) error {
					targetPrefix := c.String("target-prefix")

					cmd := summary.SummaryCmd{
						TargetPrefixOpt: targetPrefix,
					}

					return cmd.Execute()
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
