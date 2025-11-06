package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/chigua"
)

func NewChiguaCommand() *cli.Command {
  return &cli.Command{
    Name:  "chigua",
    Usage: "",
    Subcommands: []*cli.Command{
      chigua.NewPostsCommand(),
      chigua.NewMediaCommand(),
      chigua.NewTagsCommand(),
    },
  }
}
