package livetv

import (
	"context"
	"strings"
)

type onAirLogoKey struct{}

// withOnAirLogo lets the corner logo load the address set as the channel's
// logo, with the same limits as the logo in the guide.
func (s *Service) withOnAirLogo(ctx context.Context, c Channel, moment string) context.Context {
	if moment != "bug" || c.Logo == "" {
		return ctx
	}
	return context.WithValue(s.ChannelLogoContext(ctx, c, c.Logo, false), onAirLogoKey{}, c.Logo)
}

// IsOnAirLogo reports whether ref is the address withOnAirLogo set on ctx.
func IsOnAirLogo(ctx context.Context, ref string) bool {
	logo, _ := ctx.Value(onAirLogoKey{}).(string)
	return logo == ref && (strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "http://"))
}
