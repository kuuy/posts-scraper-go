package clouds

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds/cloudfront"
)

func NewCloudfrontCommand() *cli.Command {
  return &cli.Command{
    Name:  "cloudfront",
    Usage: "",
    Subcommands: []*cli.Command{
      cloudfront.NewMediaCommand(),
    },
  }
}
