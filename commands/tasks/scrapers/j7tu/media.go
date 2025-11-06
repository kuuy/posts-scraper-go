package j7tu

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/j7tu/media"
)

func NewMediaCommand() *cli.Command {
  return &cli.Command{
    Name:  "media",
    Usage: "",
    Subcommands: []*cli.Command{
      media.NewPhotosCommand(),
      media.NewVideosCommand(),
      media.NewAudiosCommand(),
    },
  }
}
