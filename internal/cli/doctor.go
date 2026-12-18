package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

func (a *app) doctorCommand() *cobra.Command {
	return &cobra.Command{
		Use: "doctor", Short: "Check configuration and native Steam paths", Args: cobra.NoArgs,
		RunE: a.withClient(func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Platform: %s/%s\nConfiguration: %s\n", runtime.GOOS, runtime.GOARCH, a.client.ConfigDir())
			failures := 0
			check := func(label string, err error) {
				if err != nil {
					fmt.Fprintf(out, "FAIL %s: %v\n", label, err)
					failures++
				} else {
					fmt.Fprintf(out, "OK   %s\n", label)
				}
			}
			d := a.client.Doctor()
			check("Supported runtime", d.Runtime)
			check("Configuration", d.Config)
			if d.Config == nil {
				check("Steam root", d.SteamRoot)
				check("Steam executable", d.SteamExe)
				check("DayZ library", d.Library)
				if d.Library == nil {
					fmt.Fprintf(out, "     Game directory: %s\n", d.GameDir)
				}
				check("Steam library metadata", d.Metadata)
				for _, path := range d.WorkshopManifests {
					fmt.Fprintf(out, "     Workshop manifest: %s\n", path)
				}
			}
			if runtime.GOOS == "windows" {
				fmt.Fprintln(out, "Manual checks: Steam online; Steam Downloads unpaused; writable NTFS DayZ directory for mod junctions.")
			} else {
				fmt.Fprintln(out, "Manual checks: Steam online; Proton enabled for DayZ; Proton BattlEye Runtime installed; Steam Downloads unpaused.")
			}
			fmt.Fprintln(out, "doctor checks local paths, not server connectivity, Workshop freshness, or successful game launch.")
			if failures > 0 {
				return fmt.Errorf("%d diagnostic check(s) failed", failures)
			}
			return nil
		}),
	}
}
