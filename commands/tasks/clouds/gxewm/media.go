package gxewm

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/gxewm/media"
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
