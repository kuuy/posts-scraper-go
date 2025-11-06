package scrapers

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/scrapers/cloudfront"
)

func NewCloudfrontCommand() *cli.Command {
  return &cli.Command{
    Name:  "cloudfront",
    Usage: "",
    Subcommands: []*cli.Command{
      cloudfront.NewPostsCommand(),
      cloudfront.NewMediaCommand(),
    },
  }
}
