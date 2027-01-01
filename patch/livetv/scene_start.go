package livetv

// sceneStartsNow reports that a scene's own video is ready as its time comes, so
// it airs at once. Waiting for the next segment would show the start of the same
// video from the title card, and then the video again from its beginning. A plate
// still waits: its animation takes over where segments meet.
func (b *broadcast) sceneStartsNow(scene broadcastPlan) bool {
	if b.mode == scene.id || b.current == nil || len(b.current.frames) == 0 {
		return false
	}
	d, ok := b.current.decoder.(*momentStreamDecoder)
	return !ok || !d.coldPlate
}

// cardMoves reports that the title card plays on. While a scene's own video is
// still opening, the card is a still picture, so that the video isn't seen twice.
func (b *broadcast) cardMoves(failed bool) bool {
	return failed || b.momentCardFrame.Video == nil
}
