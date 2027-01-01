package onair

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/mediaproc"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// A video layer can show a moment of a programme. The channel cuts it ahead of
// time; while there is none, the layer shows the programme's artwork.
const (
	maxClipSeconds = 30
	// ClipLead is how long before its scene a clip has to be ready, so that the
	// scene's file is made with it. A later one waits for the next scene.
	ClipLead   = 3 * time.Minute
	clipKept   = 72 * time.Hour
	clipPrefix = "clip:"
)

// clipPoints is where a clip is taken, as a share of the programme: far enough
// from the opening and from the ending. The next one is for a picture that is
// dark or stands still.
var clipPoints = []float64{0.30, 0.38, 0.22}

var (
	clipSource  = regexp.MustCompile(`^\{(now|next|later)\.clip\}$`)
	clipName    = regexp.MustCompile(`^(\d+)-(\d+)$`)
	errDarkClip = errors.New("the programme is dark at every point")
)

// ClipWish is a clip that a scene shows: of the programme that is on, the next
// one or the one after it.
type ClipWish struct {
	Slot    string // now, next or later
	Seconds int
}

// clipSlot is the programme whose clip a layer shows, if it shows one.
func clipSlot(l scene.Layer) string {
	src, _ := l.Src.(string)
	if found := clipSource.FindStringSubmatch(src); l.Type == "video" && found != nil {
		return found[1]
	}
	return ""
}

// ClipWishes lists the clips in the scene that r shows.
func (s *Service) ClipWishes(r core.ClipRequest) []ClipWish {
	if s == nil || s.o.FFmpeg == nil || r.AssetDigest != "" || r.ReelClipID != "" || !narratedRole(r.Moment) {
		return nil
	}
	sc, ok := s.sceneFor(r)
	if !ok || sc.Video != nil && sc.Video.Mode == "replace" {
		return nil
	}
	var wishes []ClipWish
	for _, l := range scene.VideoLayers(sc.Document) {
		slot := clipSlot(l.Layer)
		if slot == "" {
			continue
		}
		seconds := min(maxClipSeconds, max(1, int(math.Ceil(l.To-l.From-1e-6))))
		if i := slices.IndexFunc(wishes, func(w ClipWish) bool { return w.Slot == slot }); i >= 0 {
			wishes[i].Seconds = max(wishes[i].Seconds, seconds)
		} else {
			wishes = append(wishes, ClipWish{Slot: slot, Seconds: seconds})
		}
	}
	return wishes
}

// placeClips gives the layers that show a programme the clip named in r, or the
// programme's artwork while there is none.
func (s *Service) placeClips(layers []scene.Layer, r core.ClipRequest) {
	for i := range layers {
		l := &layers[i]
		s.placeClips(l.Layers, r)
		slot := clipSlot(*l)
		if slot == "" {
			continue
		}
		id := r.Bind[slot+".clip"]
		if _, err := s.clipPath(id); err == nil {
			l.Src = clipPrefix + id
			continue
		}
		picture, other := "poster", "backdrop"
		if l.Video != nil && l.Video.Reserve == other {
			picture, other = other, picture
		}
		if r.Art[slot+"."+picture] == "" && r.Art[slot+"."+other] != "" {
			picture = other
		}
		if picture == "poster" {
			l.Fit = "contain" // a poster is never cut to the shape of a video
		}
		l.Type, l.Src, l.Video = "image", "{"+slot+"."+picture+"}", nil
	}
}

func (s *Service) clipDir() string { return filepath.Join(s.o.Dir, "programme-clips") }

// clipPath is the file of a clip that exists.
func (s *Service) clipPath(id string) (string, error) {
	if !clipName.MatchString(id) {
		return "", os.ErrNotExist
	}
	path := filepath.Join(s.clipDir(), id+".mp4")
	_, err := os.Stat(path)
	return path, err
}

// ProgrammeClip finds a clip of at least that many seconds. For a scene at the
// given time it has to be ready early enough; the zero time takes any.
func (s *Service) ProgrammeClip(key core.RatingKey, seconds int, at time.Time) (string, bool) {
	files, err := os.ReadDir(s.clipDir())
	if err != nil {
		return "", false
	}
	prefix, best, id := strconv.FormatUint(uint64(key), 10)+"-", 0, ""
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".mp4")
		if !strings.HasPrefix(name, prefix) || !clipName.MatchString(name) {
			continue
		}
		length, _ := strconv.Atoi(name[len(prefix):])
		if length < seconds || id != "" && length >= best {
			continue
		}
		if info, err := f.Info(); err != nil || !at.IsZero() && info.ModTime().Add(ClipLead).After(at) {
			continue
		}
		best, id = length, name
	}
	return id, id != ""
}

// CutProgrammeClip makes the clip of a programme from a file that lasts length:
// the programme's own, or one that stands for it. Only the part that the clip
// needs is read.
func (s *Service) CutProgrammeClip(ctx context.Context, key core.RatingKey, seconds int, input string, length time.Duration) error {
	if s.o.FFmpeg == nil {
		return errors.New("ffmpeg unavailable")
	}
	seconds = min(maxClipSeconds, max(1, seconds))
	if err := os.MkdirAll(s.clipDir(), 0750); err != nil {
		return err
	}
	s.dropOldClips()
	tmp, err := os.MkdirTemp(s.clipDir(), ".new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	best := ""
	for i, share := range clipPoints {
		at := max(0, min(share*length.Seconds(), 0.9*length.Seconds()-float64(seconds)))
		file := filepath.Join(tmp, strconv.Itoa(i)+".mp4")
		dark, still := false, false
		if err = s.cutClip(ctx, input, at, seconds, file); err == nil {
			dark, still, err = s.lookAtClip(ctx, file)
		}
		if err != nil {
			break
		}
		if dark {
			continue
		}
		best = file
		if !still {
			break
		}
	}
	if best == "" && err == nil {
		err = errDarkClip
	}
	if best == "" {
		return err
	}
	return os.Rename(best, filepath.Join(s.clipDir(), fmt.Sprintf("%d-%d.mp4", uint64(key), seconds)))
}

func (s *Service) cutClip(ctx context.Context, input string, at float64, seconds int, out string) error {
	const shrink = "min(1,1280/(iw*sar))"
	result, err := mediaproc.BackgroundCommandContext(ctx, 2*time.Minute, s.o.FFmpeg(),
		"-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-threads", "2",
		"-ss", strconv.FormatFloat(at, 'f', 3, 64), "-t", strconv.Itoa(seconds), "-i", input,
		"-map", "0:V:0", "-an", "-sn", "-dn",
		"-vf", "fps=30,scale=w='trunc(iw*sar*"+shrink+"/2)*2':h='trunc(ih*"+shrink+"/2)*2',setsar=1,format=yuv420p",
		"-c:v", "libx264", "-threads", "2", "-preset", "veryfast", "-crf", "20", "-movflags", "+faststart", "-f", "mp4", out).CombinedOutput()
	if err != nil {
		return fmt.Errorf("cut: %w: %s", err, bytes.TrimSpace(result))
	}
	return nil
}

// lookAtClip tells a clip that is too dark to see, and one where nothing moves.
func (s *Service) lookAtClip(ctx context.Context, file string) (dark, still bool, err error) {
	const size = 32 * 18
	pix, err := mediaproc.BackgroundCommandContext(ctx, 30*time.Second, s.o.FFmpeg(),
		"-nostdin", "-hide_banner", "-loglevel", "error", "-threads", "1", "-i", file,
		"-vf", "fps=2,scale=32:18,format=gray", "-f", "rawvideo", "pipe:1").Output()
	if err != nil {
		return false, false, fmt.Errorf("look at the clip: %w", err)
	}
	if len(pix) < size {
		return false, false, errors.New("the clip has no pictures")
	}
	sum, moved := 0, 0
	for i, v := range pix {
		sum += int(v)
		if i >= size {
			d := int(v) - int(pix[i-size])
			moved += max(d, -d)
		}
	}
	return sum < 24*len(pix), len(pix) > size && moved < len(pix)-size, nil
}

// dropOldClips makes room: a programme that airs again later gets a new clip.
func (s *Service) dropOldClips() {
	files, _ := os.ReadDir(s.clipDir())
	for _, f := range files {
		if info, err := f.Info(); err == nil && time.Since(info.ModTime()) > clipKept {
			_ = os.RemoveAll(filepath.Join(s.clipDir(), f.Name()))
		}
	}
}

// runClips has the channels' clips prepared, one at a time.
func (s *Service) runClips(ctx context.Context, prepare func(context.Context)) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			prepare(ctx)
		}
	}
}
