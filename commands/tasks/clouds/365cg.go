package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/365cg"
)

func NewCg365Command() *cli.Command {
  return &cli.Command{
    Name:  "365cg",
    Usage: "",
    Subcommands: []*cli.Command{
      _365cg.NewMediaCommand(),
    },
  }
}
