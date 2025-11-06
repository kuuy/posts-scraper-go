package tasks

import (
  "github.com/urfave/cli/v2"
  "scraper.local/posts/commands/tasks/clouds"
)

func NewCloudsCommand() *cli.Command {
  return &cli.Command{
    Name:  "clouds",
    Usage: "",
    Subcommands: []*cli.Command{
      clouds.NewTiktok3Command(),
      clouds.NewModelfun666Command(),
      clouds.NewCloudfrontCommand(),
      clouds.NewG4es6wrCommand(),
      clouds.NewCg365Command(),
      clouds.NewChiguaCommand(),
      clouds.NewGxewmCommand(),
      clouds.NewJ7tuCommand(),
      clouds.NewMissavCommand(),
      clouds.NewXsijisheCommand(),
    },
  }
}
