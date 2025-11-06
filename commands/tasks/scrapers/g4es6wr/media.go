package g4es6wr

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/g4es6wr/media"
)

func NewMediaCommand() *cli.Command {
  return &cli.Command{
    Name:  "media",
    Usage: "",
    Subcommands: []*cli.Command{
      media.NewPhotosCommand(),
      media.NewVideosCommand(),
    },
  }
}
