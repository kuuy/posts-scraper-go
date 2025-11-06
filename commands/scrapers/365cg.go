package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/365cg"
)

func NewCg365Command() *cli.Command {
  return &cli.Command{
    Name:  "365cg",
    Usage: "",
    Subcommands: []*cli.Command{
      _365cg.NewPostsCommand(),
      _365cg.NewMediaCommand(),
      _365cg.NewTagsCommand(),
    },
  }
}
