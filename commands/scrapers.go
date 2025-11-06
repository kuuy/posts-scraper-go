package commands

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/scrapers"
)

func NewScrapersCommand() *cli.Command {
  return &cli.Command{
    Name:  "scrapers",
    Usage: "",
    Subcommands: []*cli.Command{
      scrapers.NewTiktok3Command(),
      scrapers.NewModelfun666Command(),
      scrapers.NewCloudfrontCommand(),
      scrapers.NewG4es6wrCommand(),
      scrapers.NewCg365Command(),
      scrapers.NewChiguaCommand(),
      scrapers.NewGxewmCommand(),
      scrapers.NewJ7tuCommand(),
      scrapers.NewMissavCommand(),
      scrapers.NewXsijisheCommand(),
      scrapers.NewHaijiaoCommand(),
    },
  }
}
