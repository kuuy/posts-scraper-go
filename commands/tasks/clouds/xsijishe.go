package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/xsijishe"
)

func NewXsijisheCommand() *cli.Command {
  return &cli.Command{
    Name:  "xsijishe",
    Usage: "",
    Subcommands: []*cli.Command{
      xsijishe.NewMediaCommand(),
    },
  }
}
