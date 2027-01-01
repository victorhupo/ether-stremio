package livetv

import "time"

const logoRamp = 500 * time.Millisecond

// logoFade makes the corner logo give way to the lower third: it leaves just
// before one and comes back after it. age is the time since the last showing
// began and next the time until the following one, negative when there is none.
func (o *programmeOverlays) logoFade(age, next time.Duration) byte {
	lasts := o.motion.lasts(o.lower != nil)
	if lasts == 0 {
		return 255
	}
	fade := byte(255)
	if next >= 0 && next < logoRamp {
		fade = overlayFade(next, 4*logoRamp)
	}
	if age >= 0 && age < lasts+logoRamp {
		fade = min(fade, overlayFade(age-lasts, 4*logoRamp))
	}
	return fade
}

// lasts is how long the lower third is on screen, or was the last time. still
// tells whether there is a picture of it for when it does not move.
func (m *animatedOverlay) lasts(still bool) time.Duration {
	standing := time.Duration(0)
	if still {
		standing = overlayStillSpan
	}
	if m == nil {
		return standing
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case m.showing && m.animated:
		return m.span
	case m.showing:
		return standing
	case m.moved || len(m.reel.pictures) > 0:
		return m.span
	}
	return standing
}
