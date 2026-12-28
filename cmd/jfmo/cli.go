package main

import (
	"flag"
	"fmt"
	"os"
)

const (
	defaultConfig = "/etc/jfmo/config.yaml"

	usageText = `Usage: jfmo [-c config] [--version] <command>

Commands:
  run [-a|--apply]     organize the downloads directory (dry run without --apply)
  daemon               watch the downloads directory for new files
  format [-a|--apply]  rename what is in the movie and TV libraries (dry run without --apply)

Flags:
  -c, --config <path>  config file path (default: ` + defaultConfig + `)
  -v, --version        print the version and exit
`
)

// Set by the release with -ldflags.
// oml-ignore: global-state -- the linker writes these
var (
	version = "dev"
	commit  = "unknown"
)

// parseCLI exits by itself when there is nothing to run.
func parseCLI() (configPath, cmd string, apply bool) {
	var showVersion bool

	flag.Usage = func() { fmt.Fprint(os.Stderr, usageText) }
	flag.StringVar(&configPath, "c", defaultConfig, "")
	flag.StringVar(&configPath, "config", defaultConfig, "")
	flag.BoolVar(&showVersion, "v", false, "")
	flag.BoolVar(&showVersion, "version", false, "")
	flag.Parse()

	if showVersion {
		fmt.Printf("jfmo %s+g%s\n", version, commit)
		os.Exit(0)
	}
	if flag.NArg() == 0 || flag.Arg(0) == "help" {
		fmt.Print(usageText)
		os.Exit(0)
	}

	cmd, apply, ok := parseCommand(flag.Args())
	if !ok {
		flag.Usage()
		os.Exit(exitUsage)
	}
	return configPath, cmd, apply
}

func parseCommand(args []string) (cmd string, apply, ok bool) {
	apply = len(args) == 2 && (args[1] == "-a" || args[1] == "--apply")
	switch args[0] {
	case "run", "format":
		ok = len(args) == 1 || apply
	case "daemon":
		ok = len(args) == 1
	}
	return args[0], apply, ok
}
