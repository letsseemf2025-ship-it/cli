package shared

import (
	"fmt"
	"strings"

	"github.com/cli/cli/v2/internal/gh"
	"github.com/cli/cli/v2/pkg/iostreams"
)

// AuthTokenRefreshable reports whether the token is stored by gh and can be
// renewed with `gh auth refresh`.
//
// TODO: this matches a token prefix itself. It could ask
// gh.AuthConfig.ActiveTokenType instead.
func AuthTokenRefreshable(token, src string) bool {
	return token != "" && !strings.HasSuffix(src, "_TOKEN") && strings.HasPrefix(token, "gho_")
}

func AuthTokenWriteable(authCfg gh.AuthConfig, hostname string) (string, bool) {
	cred := authCfg.ActiveToken(hostname)
	return cred.Source, (cred.Token == "" || !strings.HasSuffix(cred.Source, "_TOKEN"))
}

// WarnDoNotInterruptRefresh prints a warning on stderr that the command may refresh an expiring credential and must
// not be interrupted. A refresh spends the stored refresh token before the new one is saved, so killing the process
// in between loses the credential.
func WarnDoNotInterruptRefresh(io *iostreams.IOStreams) {
	cs := io.ColorScheme()
	fmt.Fprintf(io.ErrOut, "%s Do not interrupt: credentials may be refreshing\n", cs.WarningIcon())
}
