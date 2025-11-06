package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/j7tu"
)

func NewJ7tuCommand() *cli.Command {
  return &cli.Command{
    Name:  "j7tu",
    Usage: "",
    Subcommands: []*cli.Command{
      j7tu.NewPostsCommand(),
      j7tu.NewMediaCommand(),
      j7tu.NewTagsCommand(),
      j7tu.NewCommentsCommand(),
    },
  }
}
