package main

import (
	"cmp"
	"flag"
	"fmt"
	"os"
)

const (
	defaultConfig = "/etc/jfmo/config.yaml"

	usageText = `Usage: jfmo [-c config] [--version] <command>

Commands:
  import [-a|--apply]  import the downloads into the libraries (dry run without --apply)
  watch                import each new download as it arrives
  rename [-a|--apply]  rename what is in the movie and TV libraries (dry run without --apply)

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

// parseCLI exits by itself when there is nothing to run. Flags may come before or after the
// command.
func parseCLI() (configPath, cmd string, apply bool) {
	var (
		showVersion bool
		extra       []string
		isKnown     bool
	)

	flag.Usage = func() { fmt.Fprint(os.Stderr, usageText) }
	flag.StringVar(&configPath, "c", defaultConfig, "")
	flag.StringVar(&configPath, "config", defaultConfig, "")
	flag.BoolVar(&showVersion, "v", false, "")
	flag.BoolVar(&showVersion, "version", false, "")
	flag.BoolVar(&apply, "a", false, "")
	flag.BoolVar(&apply, "apply", false, "")
	flag.Parse()
	if cmd = flag.Arg(0); cmd != "" {
		// The flag set exits on a bad flag, so there is no error to handle.
		_ = flag.CommandLine.Parse(flag.Args()[1:])
		extra = flag.Args()
	}

	// The names of version 3 still work, for the scripts and services that use them.
	cmd = cmp.Or(map[string]string{"run": "import", "daemon": "watch"}[cmd], cmd)
	isKnown = cmd == "import" || cmd == "rename" || cmd == "watch" && !apply
	switch {
	case showVersion:
		fmt.Printf("jfmo %s+g%s\n", version, commit)
		os.Exit(0)
	case cmd == "" || cmd == "help":
		fmt.Print(usageText)
		os.Exit(0)
	case len(extra) > 0 || !isKnown:
		flag.Usage()
		os.Exit(exitUsage)
	}
	return configPath, cmd, apply
}
