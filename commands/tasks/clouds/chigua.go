package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/chigua"
)

func NewChiguaCommand() *cli.Command {
  return &cli.Command{
    Name:  "chigua",
    Usage: "",
    Subcommands: []*cli.Command{
      chigua.NewMediaCommand(),
    },
  }
}
