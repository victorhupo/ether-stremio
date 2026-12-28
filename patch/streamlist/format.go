package streamlist

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/releaseparse"
)

// The texts follow the owner's AIOStreams formatter, and the tag names and
// rules follow AIOStreams' own:
//
//	2160p 🇧🇷🇬🇧
//	Ether
//
//	BluRay · DV · 62.5 GB · 10d
//	Atmos TrueHD 7.1 · GROUP
//	Movie.Title.2023.2160p.BluRay.HEVC.DV.TrueHD.Atmos.7.1-GROUP

const maxNameLength = 64

// tagRule names a tag found by its expression, unless the exception, when
// there is one, matches too.
type tagRule struct {
	name         string
	find, except *regexp.Regexp
}

// token matches an expression as a whole word of a release name. "~" stands
// for an optional separator.
func token(expr string) *regexp.Regexp {
	expr = strings.ReplaceAll(expr, "~", `[ .\-_]?`)
	return regexp.MustCompile(`(?i)(?:^|[\s\[(_\-.,])(?:` + expr + `)(?:[\s\[()\]_.\-,]|$)`)
}

func (r tagRule) match(text string) bool {
	return r.find.MatchString(text) && (r.except == nil || !r.except.MatchString(text))
}

var (
	reRemux = regexp.MustCompile(`(?i)remux`)
	reDVD   = regexp.MustCompile(`(?i)dvd`)
	reWebRe = regexp.MustCompile(`(?i)web[ .\-_]?(dl)?[ .\-_]?(rip|cam)`)
	reDual  = token(`dual(~(audio|lang(uage)?|flac|ac3|aac2?))?`)
	reDub   = token(`dub(s|bed|bing)?`)

	// The first match is the release's quality.
	qualityTags = []tagRule{
		{"BluRay REMUX", token(`(bd|br|b|uhd)?remux`), reDVD},
		{"BluRay", token(`(bd|blu~ray)(~rip)?|br~rip`), reRemux},
		{"WEB-DL", token(`web~(dl)?`), reWebRe},
		{"WEBRip", token(`web~rip`), nil},
		{"HDRip", token(`hd~rip|web~dl~rip`), nil},
		{"HC HD-Rip", token(`hc`), nil},
		{"DVD REMUX", token(`dvd.*remux|remux.*dvd`), nil},
		{"DVDRip", token(`dvd~(rip|mux|r|full|5|9)?`), nil},
		{"HDTV", token(`(hd|pd)tv(~rip)?|tv~rip|dsr(ip)?|sat~rip`), nil},
		{"CAM", token(`(hd)?cam(~rip)?`), nil},
		{"TS", token(`telesync|(hd~)?ts|pdvd|predvd(rip)?`), nil},
		{"TC", token(`telecine|(hd~)?tc`), nil},
		{"SCR", token(`(dvd|bd|web|hd)?~scr(eener)?`), nil},
	}
	// Ether knows more spellings of the source than the rules above.
	sourceQuality = map[core.Source]string{
		core.SourceCam: "CAM", core.SourceScreener: "SCR", core.SourceDVD: "DVDRip", core.SourceHDTV: "HDTV",
		core.SourceWEBRip: "WEBRip", core.SourceWEBDL: "WEB-DL", core.SourceBluRay: "BluRay", core.SourceRemux: "BluRay REMUX",
	}
	visualTags = []tagRule{
		{"10bit", token(`10~bit|hi10p?`), nil},
		{"HDR10+", token(`hdr~10~(p(lus)?|\+)`), nil},
		{"HDR10", token(`hdr~10`), token(`hdr~10~(p(lus)?|\+)`)},
		{"HDR", token(`hdr`), token(`hdr~10(~(p(lus)?|\+))?`)},
		{"HLG", token(`hlg`), nil},
		{"DV", token(`do?(lby)?~vi?(sion)?(~atmos)?`), nil},
		{"3D", token(`(bd)?3~d`), nil},
		{"IMAX", token(`imax`), nil},
		{"AI", token(`ai(enhanced?|re~graded?)?`), nil},
		{"Upscaled", token(`(ai)?(uprez|ups(uhd|cal(ed?|ing)(uhd)?))(ai)?`), nil},
		{"SDR", token(`sdr`), nil},
		{"H-OU", token(`h(alf)?~(ou|over~under)`), nil},
		{"H-SBS", token(`(h(alf)?~)?(sbs|side~by~side)`), nil},
	}
	audioTags = []tagRule{
		{"Atmos", token(`atmos|ddpa\d?`), nil},
		{"DD+", token(`d(olby)?~d(igital)?~(p(lus)?|\+)a?(~[257]~[01])?|e~ac~3`), nil},
		{"DD", token(`d(olby)?~d(igital)?(~[257]~[01])?|ac~3`), token(`e~ac~3`)},
		{"DTS:X", token(`dts[ .\-:_]?x`), nil},
		{"DTS-HD MA", token(`dts~hd~ma`), nil},
		{"DTS-HD", token(`dts~hd`), token(`dts~hd~ma`)},
		{"DTS-ES", token(`dts~es`), nil},
		{"DTS", token(`dts`), token(`dts[ .\-:_]?(x|es|hd(~ma)?)`)},
		{"TrueHD", token(`true~hd(~[257]~[01])?`), nil},
		{"PCM", token(`l?pcm(~[257]~[01])?`), nil},
		{"OPUS", token(`opus(~[257]~[01])?`), nil},
		{"AAC", token(`q?aac(~[257]~[01])?`), nil},
		{"FLAC", token(`flac(~(lossless|[257]~[01]|x[2-4]))?`), nil},
	}

	// Portuguese always shows Brazil's flag.
	languageFlags = []struct{ name, flag string }{
		{"english", "🇬🇧"}, {"japanese", "🇯🇵"}, {"chinese", "🇨🇳"}, {"russian", "🇷🇺"}, {"arabic", "🇸🇦"},
		{"portuguese", "🇧🇷"}, {"spanish", "🇪🇸"}, {"french", "🇫🇷"}, {"german", "🇩🇪"}, {"italian", "🇮🇹"},
		{"korean", "🇰🇷"}, {"hindi", "🇮🇳"}, {"bengali", "🇧🇩"}, {"punjabi", "🇵🇰"}, {"marathi", "🇮🇳"},
		{"gujarati", "🇮🇳"}, {"tamil", "🇮🇳"}, {"telugu", "🇮🇳"}, {"kannada", "🇮🇳"}, {"malayalam", "🇮🇳"},
		{"thai", "🇹🇭"}, {"vietnamese", "🇻🇳"}, {"indonesian", "🇮🇩"}, {"turkish", "🇹🇷"}, {"hebrew", "🇮🇱"},
		{"persian", "🇮🇷"}, {"ukrainian", "🇺🇦"}, {"greek", "🇬🇷"}, {"lithuanian", "🇱🇹"}, {"latvian", "🇱🇻"},
		{"estonian", "🇪🇪"}, {"polish", "🇵🇱"}, {"czech", "🇨🇿"}, {"slovak", "🇸🇰"}, {"hungarian", "🇭🇺"},
		{"romanian", "🇷🇴"}, {"bulgarian", "🇧🇬"}, {"serbian", "🇷🇸"}, {"croatian", "🇭🇷"}, {"slovenian", "🇸🇮"},
		{"dutch", "🇳🇱"}, {"danish", "🇩🇰"}, {"finnish", "🇫🇮"}, {"swedish", "🇸🇪"}, {"norwegian", "🇳🇴"},
		{"malay", "🇲🇾"}, {releaseparse.LanguageSpanishLatino, "💃🏻"},
	}
)

func releaseName(r core.Release) string {
	if r.DisplayName != nil && *r.DisplayName != "" {
		return *r.DisplayName
	}
	return r.Name
}

// withoutTitle drops the title from the start of the name, so that a word
// in it ("A.I.", "Cam") is not read as a tag.
func withoutTitle(name, title string) string {
	words := strings.FieldsFunc(title, func(r rune) bool { return strings.ContainsRune(" ._-", r) })
	if len(words) == 0 {
		return name
	}
	for i, word := range words {
		words[i] = regexp.QuoteMeta(word)
	}
	re, err := regexp.Compile(`(?i)^[\s._\-]*` + strings.Join(words, `[\s._\-]+`))
	if err != nil {
		return name
	}
	if at := re.FindStringIndex(name); at != nil {
		return name[at[1]:]
	}
	return name
}

func matching(rules []tagRule, text string) string {
	var out []string
	for _, rule := range rules {
		if rule.match(text) {
			out = append(out, rule.name)
		}
	}
	return strings.Join(out, " ")
}

func qualityName(info core.ReleaseInfo, text string) string {
	for _, rule := range qualityTags {
		if rule.match(text) {
			return rule.name
		}
	}
	return sourceQuality[info.Source]
}

func languages(info core.ReleaseInfo, text string) string {
	var known []string
	multi := false
	for _, raw := range info.Languages {
		name := releaseparse.LanguageName(raw)
		if name == releaseparse.LanguageMulti {
			multi = true
		}
		if name != releaseparse.LanguageSpanishLatino {
			name, _, _ = strings.Cut(name, "-")
		}
		known = append(known, name)
	}
	var out strings.Builder
	switch {
	case reDual.MatchString(text):
		out.WriteString("Dual Audio")
	case multi:
		out.WriteString("🌎")
	}
	if reDub.MatchString(text) {
		out.WriteString("Dubbed")
	}
	for _, language := range languageFlags {
		if slices.Contains(known, language.name) {
			out.WriteString(language.flag)
		}
	}
	return out.String()
}

func sizeText(size int64) string {
	if size <= 0 {
		return ""
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	value, unit := float64(size), 0
	for value >= 1000 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	return strconv.FormatFloat(math.Round(value*100)/100, 'f', -1, 64) + " " + units[unit]
}

func ageText(r core.Release, now time.Time) string {
	posted := r.UsenetDate
	if posted.IsZero() {
		posted = r.PubDate
	}
	if posted.IsZero() {
		return ""
	}
	hours := int(now.Sub(posted).Hours())
	switch {
	case hours < 1:
		return ""
	case hours < 24:
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dd", hours/24)
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return strings.TrimRight(string(runes[:limit]), " ") + "…"
}

// join puts the separator between the parts that are not empty.
func join(separator string, parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), separator)
}

func stream(v frontend.ReleaseVariant, server, url string) map[string]any {
	release, info := v.Release, v.Release.Info
	full := releaseName(release)
	text := withoutTitle(full, info.Title)
	res := ""
	if info.Height > 0 {
		res = fmt.Sprintf("%dp", info.Height)
	}
	name := join("\n", join(" ", res, languages(info, text)), server)
	description := join("\n",
		join(" · ", qualityName(info, text), matching(visualTags, text), sizeText(release.Size), ageText(release, time.Now())),
		join(" · ", join(" ", matching(audioTags, text), info.Channels), info.Group),
		truncate(full, maxNameLength),
	)
	hints := map[string]any{
		// Lets the app continue a series with the same kind of release.
		"bingeGroup": strings.ToLower("ether-" + res + "-" + info.Group),
	}
	if release.Size > 0 && !info.FullSeason {
		hints["videoSize"] = release.Size
	}
	return map[string]any{"name": name, "description": description, "url": url, "behaviorHints": hints}
}
