package onair

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/braedonsaunders/ether/internal/mediaproc"
	"github.com/braedonsaunders/ether/internal/onair/encode"
	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

const (
	maxVideoLayers = 4
	// A scene with video layers takes longer to draw than others, and is drawn
	// larger: 720p unless that takes too long.
	videoSceneBudget  = 90 * time.Second
	stillVideoTimeout = 2 * time.Second
)

// videoScenePatience is how long drawing a scene in 720p may take.
var videoScenePatience = 50 * time.Second

// hasVideoLayers reports whether the scene draws videos among its layers.
func (j renderJob) hasVideoLayers() bool {
	return j.Request.AssetDigest == "" && len(scene.VideoLayers(j.Doc)) > 0
}

// renderBudget is how long drawing the scene's file may take.
func (j renderJob) renderBudget() time.Duration {
	if j.hasVideoLayers() {
		return videoSceneBudget
	}
	return 30 * time.Second
}

// validateVideoLayers checks what the scene's video layers ask for. Their
// files are checked with the other assets.
func validateVideoLayers(sc StyleScene, where string) error {
	count := 0
	var check func([]scene.Layer) error
	check = func(layers []scene.Layer) error {
		for _, l := range layers {
			if err := check(l.Layers); err != nil {
				return err
			}
			if l.Type != "video" {
				continue
			}
			if count++; count > maxVideoLayers {
				return fmt.Errorf("%s: use at most %d video layers", where, maxVideoLayers)
			}
			if sc.Role == "lowerthird" || sc.Role == "bug" {
				return fmt.Errorf("%s: video layers work in full-screen scenes; here, use the scene's background video", where)
			}
			if src, ok := l.Src.(string); !ok || !assetDigest(src) && clipSlot(l) == "" {
				return fmt.Errorf("%s, layer %q: choose a video", where, l.ID)
			}
			if v := l.Video; v != nil && v.Reserve != "" && v.Reserve != "poster" && v.Reserve != "backdrop" {
				return fmt.Errorf("%s, layer %q: choose the poster or the backdrop for when there is no clip", where, l.ID)
			}
			if v := l.Video; v != nil && (v.Offset < 0 || math.IsNaN(v.Offset) || !layerKey(v).validKey()) {
				return fmt.Errorf("%s, layer %q: check the video's start and the colour to remove", where, l.ID)
			}
		}
		return nil
	}
	return check(sc.Document.Layers)
}

// layerKey puts a layer's transparent colour where the colour of a scene's own
// video is.
func layerKey(v *scene.VideoFile) SceneVideo {
	if v == nil {
		return SceneVideo{}
	}
	return SceneVideo{KeyGreen: v.KeyGreen, KeyColor: v.KeyColor, KeyStrength: v.KeyStrength}
}

// repairVideoLayer cleans the video settings of a stored layer. It reports
// false for a video layer without a video.
func repairVideoLayer(layer map[string]any) bool {
	if layer["type"] != "video" {
		delete(layer, "video")
		return true
	}
	src, _ := layer["src"].(string)
	src = strings.TrimSpace(src)
	clip := clipSource.MatchString(src)
	if !clip && !assetDigest(src) {
		return false
	}
	layer["src"] = src
	cleanEnum(layer, "fit", "cover contain", nil)
	video, _ := layer["video"].(map[string]any)
	clean := map[string]any{}
	if offset := numOr(video["offset"], 0); offset > 0 && !math.IsInf(offset, 0) {
		clean["offset"] = offset
	}
	for _, name := range []string{"sound", "keyGreen"} {
		if video[name] == true {
			clean[name] = true
		}
	}
	clean["keyColor"], clean["keyStrength"] = video["keyColor"], video["keyStrength"]
	repairKeyFields(clean)
	if clip {
		// A clip has no sound, and starts where it was cut.
		delete(clean, "offset")
		delete(clean, "sound")
		if video["reserve"] == "backdrop" {
			clean["reserve"] = "backdrop"
		}
	}
	delete(layer, "video")
	if len(clean) > 0 {
		layer["video"] = clean
	}
	return true
}

// sceneMovies plays the video layers of a scene while the scene is drawn.
type sceneMovies struct {
	ctx    context.Context
	ffmpeg string
	layers []*movieLayer
	loop   bool // the scene runs there and back, the videos only ahead
}

type movieLayer struct {
	scene.VideoLayer
	path   string
	key    *ColorKey
	movie  *raster.Movie
	frames *movieFrames
}

// openMovies finds the files of the scene's video layers and gives each layer
// a picture in the job's bindings.
func (s *Service) openMovies(ctx context.Context, j *renderJob) (*sceneMovies, error) {
	m := &sceneMovies{ctx: ctx, ffmpeg: s.o.FFmpeg(), loop: assetLoop(j.Doc.Moment)}
	for _, l := range scene.VideoLayers(j.Doc) {
		path, err := s.moviePath(ctx, scene.Eval(l.Src, j.Bind.Bindings, l.From))
		if err != nil {
			return nil, fmt.Errorf("video of layer %q: %w", l.ID, err)
		}
		if j.Doc.Moment == "standby" {
			// This scene stands still, but its videos move.
			l.From, l.To = 0, j.Doc.Duration
		}
		layer := &movieLayer{VideoLayer: l, path: path, key: layerKey(l.Video).key(), movie: &raster.Movie{}}
		j.Bind.Assets[raster.MovieKey(l.ID)] = layer.movie
		m.layers = append(m.layers, layer)
	}
	return m, nil
}

// moviePath is the file of a layer's source: a Library video or a programme's clip.
func (s *Service) moviePath(ctx context.Context, src scene.Value) (string, error) {
	name, _ := src.(string)
	if id, ok := strings.CutPrefix(name, clipPrefix); ok {
		return s.clipPath(id)
	}
	var kind string
	if err := s.db.QueryRowContext(ctx, "SELECT kind FROM onair_assets WHERE digest=?", name).Scan(&kind); err != nil {
		return "", err
	}
	if kind != "video" {
		return "", assetProblem{copy: invalidAssetChoice}
	}
	return s.assetPath(ctx, name)
}

func (m *sceneMovies) stop() {
	for _, l := range m.layers {
		l.close()
	}
}

func (l *movieLayer) close() {
	if l.frames != nil {
		l.frames.Close()
		l.frames = nil
	}
}

func (l *movieLayer) offset() float64 {
	if l.Video == nil {
		return 0
	}
	return l.Video.Offset
}

// advance shows picture i of the scene, drawn width pixels wide, in every
// layer. The pictures have to be asked for in order; the first starts over.
func (m *sceneMovies) advance(i, width int) error {
	at := float64(i) / 30
	for _, l := range m.layers {
		if i == 0 {
			l.close()
			l.movie.Picture = nil
			l.movie.Version++
		}
		if at < l.From-1e-6 || !m.loop && at >= l.To {
			continue
		}
		if l.frames == nil {
			span := l.To - l.From
			if m.loop {
				span = 60
			}
			var err error
			if l.frames, err = l.open(m.ctx, m.ffmpeg, l.offset(), span, width); err != nil {
				return err
			}
		}
		if err := l.next(); err != nil {
			return err
		}
	}
	return nil
}

func (l *movieLayer) next() error {
	fresh, err := l.frames.Next(l.movie.Picture, l.key)
	if err != nil {
		return fmt.Errorf("video of layer %q: %w", l.ID, err)
	}
	if fresh != nil {
		l.movie.Picture = fresh
		l.movie.Version++
	}
	return nil
}

// movieSounds is what the scene's video layers add to its sound.
func (s *Service) movieSounds(ctx context.Context, j renderJob, m *sceneMovies) []encode.SoundInput {
	var sounds []encode.SoundInput
	for _, l := range m.layers {
		if l.Video == nil || !l.Video.Sound || j.Doc.Moment == "standby" || !s.hasSound(ctx, l.path) {
			continue
		}
		end := l.Video.Offset + l.To - l.From
		sounds = append(sounds, encode.SoundInput{Path: l.path, At: l.From, Start: l.Video.Offset, End: &end, Volume: 1, FadeOut: 0.3})
	}
	return sounds
}

var errSlowScene = errors.New("the scene takes too long to draw")

// renderVideoLayers makes the file of a scene that has videos among its layers.
func (s *Service) renderVideoLayers(ctx context.Context, j renderJob, out string, sounds []encode.SoundInput, background *encode.VideoInput) error {
	if s.o.FFmpeg == nil {
		return fmt.Errorf("ffmpeg unavailable")
	}
	movies, err := s.openMovies(ctx, &j)
	if err != nil {
		return err
	}
	defer movies.stop()
	sounds = append(sounds, s.movieSounds(ctx, j, movies)...)
	for _, size := range [][2]int{{1280, 720}, {640, 360}} {
		opts := encode.Options{Workers: 1, Width: size[0], Height: size[1], Audio: j.Doc.Audio, Sounds: sounds, Background: background}
		err = s.encodeVideoLayers(ctx, j, movies, out, opts, size[0] > 640)
		if !errors.Is(err, errSlowScene) {
			return err
		}
		s.o.Logger.Info("scene with videos is slow to draw; drawing it smaller", "look", j.Look, "moment", j.Doc.Moment)
	}
	return err
}

func (s *Service) encodeVideoLayers(ctx context.Context, j renderJob, movies *sceneMovies, out string, opts encode.Options, hurry bool) error {
	count := int(j.Doc.Duration * 30)
	var draw func(int) *image.RGBA
	if j.keyed() && opts.Background != nil {
		drawn, stop := keyedFrames(ctx, s.o.FFmpeg(), j, *opts.Background, opts.Width, opts.Height)
		defer stop()
		draw, opts.Background = drawn, nil
	} else {
		sequence := raster.NewSequence(j.Doc, j.Bind, opts.Width, opts.Height)
		draw = func(i int) *image.RGBA {
			t := float64(i) / 30
			if j.Doc.Moment == "standby" {
				t = max(1, j.Doc.Poster)
			} else if assetLoop(j.Doc.Moment) {
				t = min(t, j.Doc.Duration-t)
			}
			return sequence.Frame(t)
		}
	}
	began, slow := time.Now(), false
	err := encode.WithOptions(ctx, s.o.FFmpeg(), func(i int) *image.RGBA {
		if hurry && i >= 30 && time.Since(began)/time.Duration(i)*time.Duration(count) > videoScenePatience {
			slow = true
			panic(errSlowScene) // the encoder reports it as this picture's error
		}
		if err := movies.advance(i, opts.Width); err != nil {
			panic(err)
		}
		return draw(i)
	}, count, 30, "", out, opts)
	if slow {
		return errSlowScene
	}
	return err
}

// stillMovies shows each video layer as it is t seconds into the scene, for
// the picture that airs until the scene's file is ready.
func (s *Service) stillMovies(ctx context.Context, j *renderJob, t float64, width int) {
	if !j.hasVideoLayers() || s.o.FFmpeg == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, stillVideoTimeout)
	defer cancel()
	movies, err := s.openMovies(ctx, j)
	if err != nil {
		s.o.Logger.Debug("onair still without its videos", "look", j.Look, "moment", j.Doc.Moment, "error", err)
		return
	}
	defer movies.stop()
	for _, l := range movies.layers {
		if t < l.From || t >= l.To {
			continue
		}
		if l.frames, err = l.open(ctx, movies.ffmpeg, l.offset()+t-l.From, 0.5, width); err == nil {
			err = l.next()
		}
		if err != nil {
			s.o.Logger.Debug("onair still without a video", "look", j.Look, "moment", j.Doc.Moment, "error", err)
		}
	}
}

// movieFrames reads a video in its own shape, no larger than it is shown. After
// its end it has no new pictures.
type movieFrames struct {
	cmd      *mediaproc.Cmd
	pipe     io.ReadCloser
	out      *bufio.Reader
	problems *bytes.Buffer
	last     []byte
	spare    []byte
	started  bool
	done     bool
}

// open starts reading the layer's file for a scene that is width pixels wide.
func (l *movieLayer) open(ctx context.Context, ffmpeg string, start, span float64, width int) (*movieFrames, error) {
	pixels := float64(width) / 1920
	w := max(2, min(float64(width), math.Ceil(l.Width*pixels)))
	h := max(2, min(float64(width)*9/16, math.Ceil(l.Height*pixels)))
	shrink := fmt.Sprintf("min(1,max(%g/(iw*sar),%g/ih))", w, h)
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-threads", "2"}
	args = append(args, clearVideoDecoder(l.path)...)
	if start > 0 {
		args = append(args, "-ss", strconv.FormatFloat(start, 'f', 6, 64))
	}
	args = append(args, "-i", l.path, "-map", "0:v:0", "-an", "-sn", "-dn",
		"-t", strconv.FormatFloat(span, 'f', 3, 64),
		"-vf", fmt.Sprintf("setpts=PTS-STARTPTS,fps=30,scale=w='max(2,round(iw*sar*%s))':h='max(2,round(ih*%s))',format=rgba", shrink, shrink),
		"-f", "image2pipe", "-c:v", "pam", "pipe:1")
	cmd := mediaproc.CommandContext(ctx, videoFramesTimeout, ffmpeg, args...)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	f := &movieFrames{cmd: cmd, pipe: pipe, out: bufio.NewReaderSize(pipe, 1<<20), problems: &bytes.Buffer{}}
	cmd.Stderr = f.problems
	if err := cmd.Start(); err != nil {
		_ = pipe.Close()
		return nil, err
	}
	return f, nil
}

func (f *movieFrames) Close() {
	f.cmd.Abort()
	_ = f.pipe.Close()
}

// size reads what comes before a picture's pixels.
func (f *movieFrames) size() (width, height int, err error) {
	for {
		line, err := f.out.ReadString('\n')
		if err != nil {
			return 0, 0, err
		}
		name, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch name {
		case "WIDTH":
			width, err = strconv.Atoi(value)
		case "HEIGHT":
			height, err = strconv.Atoi(value)
		case "DEPTH":
			if value != "4" {
				err = fmt.Errorf("picture with %s channels", value)
			}
		case "ENDHDR":
			if width < 1 || height < 1 || width > 8192 || height > 8192 {
				return 0, 0, fmt.Errorf("picture of %d by %d", width, height)
			}
			return width, height, nil
		}
		if err != nil {
			return 0, 0, err
		}
	}
}

// Next draws the next picture, without the colour in key, on canvas if it has
// the right size. It returns nil when the picture stays the same.
func (f *movieFrames) Next(canvas *image.RGBA, key *ColorKey) (*image.RGBA, error) {
	if f.done {
		return nil, nil
	}
	width, height, err := f.size()
	if err == nil {
		if n := 4 * width * height; len(f.spare) != n {
			f.spare = make([]byte, n)
		}
		_, err = io.ReadFull(f.out, f.spare)
	}
	if err != nil {
		f.done = true
		// A video that ends before the layer does keeps its last picture, and
		// one that starts after its own end has none.
		if failed := f.cmd.Wait(); failed != nil && !f.started {
			return nil, fmt.Errorf("read: %w: %s", failed, bytes.TrimSpace(f.problems.Bytes()))
		}
		return nil, nil
	}
	if f.started && bytes.Equal(f.last, f.spare) {
		return nil, nil
	}
	f.last, f.spare, f.started = f.spare, f.last, true
	if canvas == nil || canvas.Rect.Dx() != width || canvas.Rect.Dy() != height {
		canvas = image.NewRGBA(image.Rect(0, 0, width, height))
	}
	if key != nil {
		key.Apply(canvas.Pix, f.last)
	} else {
		draw.Draw(canvas, canvas.Rect, &image.NRGBA{Pix: f.last, Stride: 4 * width, Rect: canvas.Rect}, image.Point{}, draw.Src)
	}
	return canvas, nil
}
