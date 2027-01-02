package onair

import (
	"bytes"
	"io"
	"os"
)

// clearVideoHead is how much of a file is read to know it. What a WebM file has
// inside is described at its beginning.
const clearVideoHead = 256 << 10

// clearVideoDecoder returns the ffmpeg arguments that go before a WebM video
// with transparency. The decoder that ffmpeg picks itself drops it. Any other
// file gives nil.
func clearVideoDecoder(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	head, err := io.ReadAll(io.LimitReader(f, clearVideoHead))
	if err != nil || !bytes.HasPrefix(head, []byte("\x1a\x45\xdf\xa3")) || !hasAlphaMode(head) {
		return nil
	}
	switch {
	case bytes.Contains(head, []byte("V_VP9")):
		return []string{"-c:v", "libvpx-vp9"}
	case bytes.Contains(head, []byte("V_VP8")):
		return []string{"-c:v", "libvpx"}
	}
	return nil
}

// hasAlphaMode looks for the mark that a WebM track has transparency: the
// element 53C0, the length of its number, and the number 1.
func hasAlphaMode(head []byte) bool {
	for {
		at := bytes.Index(head, []byte("\x53\xc0"))
		if at < 0 {
			return false
		}
		if head = head[at+2:]; len(head) == 0 {
			return false
		}
		if n := int(head[0]) - 0x80; n >= 1 && n <= 8 && n < len(head) && head[n] == 1 {
			return true
		}
	}
}

// clearVideoEncoder makes a part of such a video without losing its transparency.
var clearVideoEncoder = []string{
	"-c:v", "libvpx-vp9", "-pix_fmt", "yuva420p", "-auto-alt-ref", "0", "-deadline", "realtime", "-cpu-used", "8",
	"-row-mt", "1", "-b:v", "0", "-crf", "24", "-threads", "4", "-c:a", "libopus", "-ac", "2",
}
