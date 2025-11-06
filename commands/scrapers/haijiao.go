package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers/haijiao"
)

func NewHaijiaoCommand() *cli.Command {
  return &cli.Command{
    Name:  "haijiao",
    Usage: "",
    Subcommands: []*cli.Command{
      haijiao.NewPostsCommand(),
      haijiao.NewUsersCommand(),
    },
  }
}
