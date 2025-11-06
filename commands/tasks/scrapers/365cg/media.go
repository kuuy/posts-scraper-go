package _365cg

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/365cg/media"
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
