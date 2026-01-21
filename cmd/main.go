package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/antegral/risu-parser/internal/tui"
	"github.com/antegral/risu-parser/pkg/common"
	"github.com/antegral/risu-parser/pkg/parser"
)

var version = "0.1.0"

func main() {
	// Parse flags
	password := flag.String("password", "", "Password for encrypted cards")
	showVersion := flag.Bool("version", false, "Show version")
	nerdFont := flag.Bool("nerd-font", false, "Use Nerd Font icons for type indicators")
	pathFlag := flag.String("p", "", "Extract field path (e.g., data.name or data.items[0])")
	flag.Parse()

	if *showVersion {
		fmt.Printf("risu-parse version %s\n", version)
		os.Exit(0)
	}

	// Check arguments
	args := flag.Args()
	if len(args) < 1 {
		printUsage()
		os.Exit(1)
	}

	filepath := args[0]

	// Parse file
	result, err := parser.ParseFile(filepath, *password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing file: %v\n", err)
		if result != nil && len(result.Errors) > 0 {
			for _, e := range result.Errors {
				fmt.Fprintf(os.Stderr, "  - %v\n", e)
			}
		}
		os.Exit(1)
	}

	// If -p flag is set, extract and print the value
	if *pathFlag != "" {
		value, err := common.ExtractPath(result.RawData, *pathFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(common.FormatValue(value))
		os.Exit(0)
	}

	// Run TUI
	if err := tui.Run(result, *nerdFont); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`RisuAI File Parser - Parse and visualize RisuAI file formats

Usage:
    %s [options] <file>

Supported formats:
    .risum        - RisuModule (lorebook, regex, triggers)
    .risupreset   - Bot preset (encrypted)
    .risup        - Bot preset (RPack + encrypted)
    .charx        - Character archive (ZIP)
    .jpg/.jpeg    - Character archive (ZIP disguised)
    .png          - PNG character card (tEXt chunks)
    .json         - JSON character card / preset

Options:`, os.Args[0])
	flag.PrintDefaults()
	fmt.Println(`
Controls:
    ↑/↓, j/k     Navigate tree
    ←/→, h/l     Collapse/expand nodes
    Enter/Space  Toggle node
    e            Expand all
    c            Collapse all
    d            Toggle detail panel
    v            Full view (no truncation)
    Home/g       Go to top
    End/G        Go to bottom
    PgUp/PgDn    Page up/down
    q            Quit

Note: Use --nerd-font for enhanced icons (requires Nerd Font)`)
}
