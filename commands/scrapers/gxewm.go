package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/gxewm"
)

func NewGxewmCommand() *cli.Command {
  return &cli.Command{
    Name:  "gxewm",
    Usage: "",
    Subcommands: []*cli.Command{
      gxewm.NewPostsCommand(),
      gxewm.NewMediaCommand(),
      gxewm.NewTagsCommand(),
    },
  }
}
