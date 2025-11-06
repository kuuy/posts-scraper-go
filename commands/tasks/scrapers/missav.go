package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/missav"
)

func NewMissavCommand() *cli.Command {
  return &cli.Command{
    Name:  "missav",
    Usage: "",
    Subcommands: []*cli.Command{
      missav.NewPostsCommand(),
      missav.NewMediaCommand(),
      missav.NewAiCommand(),
    },
  }
}
