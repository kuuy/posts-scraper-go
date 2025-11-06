package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/g4es6wr"
)

func NewG4es6wrCommand() *cli.Command {
  return &cli.Command{
    Name:  "g4es6wr",
    Usage: "",
    Subcommands: []*cli.Command{
      g4es6wr.NewPostsCommand(),
      g4es6wr.NewMediaCommand(),
      g4es6wr.NewTagsCommand(),
    },
  }
}
