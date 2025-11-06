package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/tiktok3"
)

func NewTiktok3Command() *cli.Command {
  return &cli.Command{
    Name:  "tiktok3",
    Usage: "",
    Subcommands: []*cli.Command{
      tiktok3.NewPostsCommand(),
      tiktok3.NewMediaCommand(),
    },
  }
}
