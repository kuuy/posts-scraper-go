package tiktok3

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/tiktok3/media"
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
