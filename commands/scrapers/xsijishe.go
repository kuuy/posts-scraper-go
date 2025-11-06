package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/xsijishe"
)

func NewXsijisheCommand() *cli.Command {
  return &cli.Command{
    Name:  "xsijishe",
    Usage: "",
    Subcommands: []*cli.Command{
      xsijishe.NewPostsCommand(),
      xsijishe.NewMediaCommand(),
    },
  }
}
