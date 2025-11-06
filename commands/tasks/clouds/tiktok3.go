package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/tiktok3"
)

func NewTiktok3Command() *cli.Command {
  return &cli.Command{
    Name:  "tiktok3",
    Usage: "",
    Subcommands: []*cli.Command{
      tiktok3.NewMediaCommand(),
    },
  }
}
