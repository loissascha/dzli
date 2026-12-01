// Package launch constructs Steam arguments without shell interpolation.
package launch

import (
	"fmt"
	"strings"

	"github.com/loissascha/dzli/internal/server"
	"github.com/loissascha/dzli/internal/steam"
)

func Arguments(target server.Target, profile string, mods []string) ([]string, error) {
	if _, err := server.NewTarget(target.Address, int(target.QueryPort)); err != nil {
		return nil, err
	}
	if strings.TrimSpace(profile) == "" || strings.ContainsAny(profile, "\"\r\n\x00") {
		return nil, fmt.Errorf("invalid player profile name")
	}
	for _, mod := range mods {
		if !strings.HasPrefix(mod, "@dzli-") || strings.ContainsAny(mod, ";\" /\\\r\n\x00") {
			return nil, fmt.Errorf("invalid staged mod name %q", mod)
		}
	}
	args := []string{"-applaunch", steam.AppID, "-nolauncher", "-world=empty", "-connect=" + target.Address, "-name=" + profile}
	if len(mods) > 0 {
		args = append(args, "-mod="+strings.Join(mods, ";"))
	}
	return args, nil
}
