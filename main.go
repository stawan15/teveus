package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/stawan15/teveus/internal/ui"
)

// version is set at release time with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	// A subcommand comes before the flags: `teveus mcp add …`, `teveus mcp list`.
	// Everything else is the interactive app.
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		os.Exit(mcpCommand(os.Args[2:]))
	}
	modelID := flag.String("model", "", "model ID or alias (e.g. provider/model)")
	mode := flag.String("mode", "", "permission mode: auto, plan (default auto; legacy names normalise to auto)")
	resume := flag.String("resume", "", "resume a session by ID")
	themeName := flag.String("theme", "", "colour theme: signal, minimal, teal, tokyo-night, catppuccin, gruvbox, high-contrast, light")
	showVersion := flag.Bool("version", false, "print the version and exit")
	prompt := flag.String("p", "", "run one prompt without the UI and print the reply (tools needing approval are denied unless -mode allows them)")
	asJSON := flag.Bool("json", false, "with -p: print the reply, cost and token counts as JSON")
	flag.Parse()
	if version == "dev" {
		// go install …@v0.1.0 records the module version in the binary.
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			version = strings.TrimPrefix(bi.Main.Version, "v")
		}
	}
	if *showVersion {
		fmt.Println("teveus", version)
		return
	}

	cwd, _ := os.Getwd()
	settings := ui.LoadSettings()
	// Avoid the blocking OSC 11 terminal query when the user already picked a theme.
	dark := true
	if *themeName == "" && settings.Theme == "" {
		dark = lipgloss.HasDarkBackground()
	}
	cfg := ui.Config{Cwd: cwd, Model: *modelID, Mode: *mode, Resume: *resume, Dark: dark, Theme: *themeName, Settings: settings,
		AskTrust: !ui.FolderTrusted(cwd), Version: version, KeyOut: os.Stdout}

	if *prompt != "" {
		cfg.KeyOut = nil
		if err := ui.RunHeadless(cfg, *prompt, *asJSON, os.Stdout, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, "teveus:", err)
			os.Exit(1)
		}
		return
	}

	progOpts := []tea.ProgramOption{tea.WithAltScreen()}
	// A key or a wheel notch shows up on the next tick of the renderer, so the
	// 60 FPS default is up to 16 ms of delay on every scroll. The renderer
	// skips a frame whose buffer did not change.
	progOpts = append(progOpts, tea.WithFPS(60))
	if !settings.NoMouse {
		progOpts = append(progOpts, tea.WithMouseCellMotion())
	}
	if in, ok := ui.SplitKeysGuard(); ok {
		progOpts = append(progOpts, tea.WithInput(in))
	}
	model := ui.New(cfg)
	p := tea.NewProgram(model, progOpts...)
	// A stop signal that didn't come from ctrl+z (SIGTSTP from elsewhere, or
	// SIGTTIN/SIGTTOU from a background group) would stop the process with the
	// terminal still in the alternate screen and mouse capture still on.
	stopSuspend := ui.SuspendGuard(model, p)
	_, err := p.Run()
	stopSuspend()
	fmt.Print("\x1b[=0;1u") // key protocol back to legacy, however the app exited
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// An update replaces the binary under us, so the app stops rather than
	// carrying on in a process whose terminal has been handed to an installer
	// and back. Say what to do now that we are back in a normal shell.
	if v := model.Updated(); v != "" {
		fmt.Println("✓ teveus " + v + " is installed. Start it again to use it.")
	}
}
