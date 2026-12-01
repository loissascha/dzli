package cli

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/loissascha/dzli/internal/config"
	"github.com/loissascha/dzli/internal/steam"
	"github.com/spf13/cobra"
)

func (a *app) doctorCommand() *cobra.Command {
	return &cobra.Command{
		Use: "doctor", Short: "Check configuration and native Steam paths", Args: cobra.NoArgs,
		RunE: a.locked(func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Platform: %s/%s\nConfiguration: %s\n", runtime.GOOS, runtime.GOARCH, a.dir)
			failures := 0
			check := func(label string, err error) {
				if err != nil {
					fmt.Fprintf(out, "FAIL %s: %v\n", label, err)
					failures++
				} else {
					fmt.Fprintf(out, "OK   %s\n", label)
				}
			}
			check("Linux runtime", steam.RequireLinux())
			c, err := config.Load(a.dir)
			check("Configuration", err)
			if err == nil {
				var rootErr error
				if !steam.IsRoot(c.SteamRoot) {
					rootErr = fmt.Errorf("missing steamapps directory at %s", c.SteamRoot)
				}
				check("Steam root", rootErr)
				check("Steam executable", steam.ValidateExecutable(c.SteamExe))
				game, err := steam.GameDir(c.Library)
				check("DayZ library", err)
				if err == nil {
					fmt.Fprintf(out, "     Game directory: %s\n", game)
				}
				libraries, err := steam.Libraries(c.SteamRoot)
				check("Steam library metadata", err)
				for _, library := range libraries {
					fmt.Fprintf(out, "     Workshop manifest: %s\n", filepath.Join(library, "steamapps", "workshop", "appworkshop_"+steam.AppID+".acf"))
				}
			}
			fmt.Fprintln(out, "Manual checks: Steam online; Proton enabled for DayZ; Proton BattlEye Runtime installed; Steam Downloads unpaused.")
			fmt.Fprintln(out, "doctor checks local paths, not server connectivity, Workshop freshness, or successful game launch.")
			if failures > 0 {
				return fmt.Errorf("%d diagnostic check(s) failed", failures)
			}
			return nil
		}),
	}
}
