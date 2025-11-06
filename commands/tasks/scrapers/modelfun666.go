package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/modelfun666"
)

func NewModelfun666Command() *cli.Command {
  return &cli.Command{
    Name:  "modelfun666",
    Usage: "",
    Subcommands: []*cli.Command{
      modelfun666.NewPostsCommand(),
      modelfun666.NewMediaCommand(),
    },
  }
}
