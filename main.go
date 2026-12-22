package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/chrisrob11/ancestrydl/commands"
	"github.com/urfave/cli/v3"
)

var (
	// Version is set via ldflags during build
	Version = "dev"
	// BuildDate is set via ldflags during build
	BuildDate = "unknown"
)

func main() {
	if err := newApp().Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func newApp() *cli.Command {
	return &cli.Command{
		Name:    "ancestrydl",
		Usage:   "Download your family tree data from Ancestry.com",
		Version: fmt.Sprintf("%s (built %s)", Version, BuildDate),
		Commands: []*cli.Command{
			{
				Name:    "login",
				Aliases: []string{"l"},
				Usage:   "Authenticate with Ancestry.com",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "username",
						Aliases:  []string{"u"},
						Usage:    "Ancestry.com email/username",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "password",
						Aliases:  []string{"p"},
						Usage:    "Ancestry.com password",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "2fa",
						Usage: "2FA method to auto-select: 'email' or 'phone' (if account has 2FA enabled)",
					},
				},
				Action: loginCommand,
			},
			{
				Name:    "logout",
				Aliases: []string{"lo"},
				Usage:   "Remove stored credentials",
				Action:  logoutCommand,
			},
			{
				Name:    "list-trees",
				Aliases: []string{"ls"},
				Usage:   "List all available family trees",
				Action:  listTreesCommand,
			},
			{
				Name:      "list-people",
				Aliases:   []string{"lp"},
				Usage:     "List all people in a family tree",
				ArgsUsage: "<tree-id>",
				Action:    listPeopleCommand,
			},
			{
				Name:    "config",
				Aliases: []string{"cfg"},
				Usage:   "Manage configuration settings",
				Commands: []*cli.Command{
					{
						Name:      "set-default-tree",
						Usage:     "Set the default tree ID",
						ArgsUsage: "<tree-id>",
						Action:    setDefaultTreeCommand,
					},
					{
						Name:    "show",
						Aliases: []string{"s"},
						Usage:   "Show current configuration",
						Action:  showConfigCommand,
					},
				},
			},
			{
				Name:      "download-tree",
				Aliases:   []string{"dl"},
				Usage:     "Download complete family tree with all data and media",
				ArgsUsage: "[tree-id]",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "Output directory",
						Value:   "./ancestry-export",
					},
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable verbose logging (writes an outline of each HTTP request and response to http_log.txt)",
					},
				},
				Action: downloadTreeCommand,
			},
			{
				Name:      "download-record",
				Aliases:   []string{"dr"},
				Usage:     "Download a specific record",
				ArgsUsage: "",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "tree-id",
						Usage: "The ID of the tree to download the record from",
					},
					&cli.StringFlag{
						Name:  "person-id",
						Usage: "The ID of the person to download the record for",
					},
					&cli.StringFlag{
						Name:  "source-id",
						Usage: "The ID of the source to download the record from",
					},
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable verbose logging (writes an outline of each HTTP request and response to http_log.txt)",
					},
				},
				Action: downloadRecordCommand,
			},
			{
				Name:      "download-sources",
				Aliases:   []string{"ds"},
				Usage:     "Download all sources for all people in a tree",
				ArgsUsage: "[tree-id]",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "Output directory",
					},
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable verbose logging",
					},
				},
				Action: downloadSourcesCommand,
			},
			{
				Name:  "test-browser",
				Usage: "Test browser automation (opens browser and navigates to Ancestry.com)",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "username",
						Aliases: []string{"u"},
						Usage:   "Ancestry.com email/username (optional, for testing login)",
					},
					&cli.StringFlag{
						Name:    "password",
						Aliases: []string{"p"},
						Usage:   "Ancestry.com password (optional, for testing login)",
					},
					&cli.StringFlag{
						Name:  "2fa",
						Usage: "2FA method to auto-select: 'email' or 'phone' (optional)",
					},
					&cli.BoolFlag{
						Name:  "no-submit",
						Usage: "Fill login form but don't submit (for testing/debugging)",
					},
					&cli.BoolFlag{
						Name:  "capture-network",
						Usage: "Capture and display all API network requests",
					},
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "Save captured network requests to file (JSON format)",
					},
				},
				Action: testBrowserCommand,
			},
		},
	}
}

// Command stubs - to be implemented in separate commits
func loginCommand(_ context.Context, c *cli.Command) error {
	return commands.Login(c)
}

func logoutCommand(_ context.Context, c *cli.Command) error {
	return commands.Logout(c)
}

func listTreesCommand(_ context.Context, c *cli.Command) error {
	return commands.ListTrees(c)
}

func listPeopleCommand(_ context.Context, c *cli.Command) error {
	return commands.ListPeople(c)
}

func setDefaultTreeCommand(_ context.Context, c *cli.Command) error {
	return commands.SetDefaultTree(c)
}

func showConfigCommand(_ context.Context, c *cli.Command) error {
	return commands.ShowConfig(c)
}

func downloadTreeCommand(_ context.Context, c *cli.Command) error {
	return commands.DownloadTree(c)
}

func downloadRecordCommand(_ context.Context, c *cli.Command) error {
	return commands.DownloadRecord(c)
}

func downloadSourcesCommand(_ context.Context, c *cli.Command) error {
	return commands.DownloadSources(c)
}

func testBrowserCommand(_ context.Context, c *cli.Command) error {
	return commands.TestBrowser(c)
}
