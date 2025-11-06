package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/missav"
)

func NewMissavCommand() *cli.Command {
  return &cli.Command{
    Name:  "missav",
    Usage: "",
    Subcommands: []*cli.Command{
      missav.NewMediaCommand(),
    },
  }
}
