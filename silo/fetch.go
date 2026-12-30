package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Config struct {
	MediaPaths   []string
	Languages    []string
	APIKey       string
	IncludeAI    bool
	MaxDownloads int
}

type Stats struct{ Videos, Downloaded, NotFound, Errors int }

var (
	videoExt = map[string]bool{".mkv": true, ".mp4": true, ".avi": true, ".m4v": true, ".mov": true, ".ts": true, ".wmv": true}
	subExt   = map[string]bool{".srt": true, ".ass": true, ".ssa": true, ".vtt": true}
	extraRe  = regexp.MustCompile(`(?i)(^|[ ._-])(sample|trailer)$`)
	extraDir = map[string]bool{"extras": true, "featurettes": true, "trailers": true, "samples": true, "behind the scenes": true, "deleted scenes": true}
	// Autres noms d'une langue : dans les réglages ou dans un fichier déjà présent.
	aliases = map[string][]string{
		"ar": {"ara", "arabic"}, "bg": {"bul", "bulgarian"}, "cs": {"cze", "ces", "czech"},
		"da": {"dan", "danish"}, "de": {"ger", "deu", "german"}, "el": {"gre", "ell", "greek"},
		"en": {"eng", "english"}, "es": {"spa", "spanish"}, "ea": {"es-419"},
		"fi": {"fin", "finnish"}, "fr": {"fre", "fra", "french"}, "he": {"heb", "hebrew"},
		"hu": {"hun", "hungarian"}, "it": {"ita", "italian"}, "ja": {"jpn", "japanese"},
		"ko": {"kor", "korean"}, "nl": {"dut", "nld", "dutch"}, "no": {"nor", "norwegian"},
		"pb": {"pt-br", "pob"}, "pl": {"pol", "polish"}, "pt": {"por", "portuguese"},
		"ro": {"rum", "ron", "romanian"}, "ru": {"rus", "russian"}, "sv": {"swe", "swedish"},
		"tr": {"tur", "turkish"}, "zh": {"chi", "zho", "chinese"}, "zt": {"zh-tw", "zh-hk"},
	}
)

func parseLanguages(s string) []string {
	var out []string
	for _, l := range strings.Split(strings.ToLower(s), ",") {
		l = strings.TrimSpace(l)
		// L'API répond toujours avec son propre code (« fr » pour « fre »).
		for code, names := range aliases {
			if slices.Contains(names, l) {
				l = code
			}
		}
		if len(l) >= 2 && len(l) <= 3 && !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

// hasSubtitle cherche « Film.fr.srt » à côté de la vidéo ou dans Subs/.
func hasSubtitle(video, lang string) bool {
	dir := filepath.Dir(video)
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(video), filepath.Ext(video)))
	names := append([]string{lang}, aliases[lang]...)
	for _, d := range []string{dir, filepath.Join(dir, "Subs"), filepath.Join(dir, "Subtitles")} {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			n := strings.ToLower(e.Name())
			if !subExt[filepath.Ext(n)] {
				continue
			}
			rest, ok := strings.CutPrefix(strings.TrimSuffix(n, filepath.Ext(n)), base+".")
			if ok && slices.ContainsFunc(strings.Split(rest, "."), func(p string) bool { return slices.Contains(names, p) }) {
				return true
			}
		}
	}
	return false
}

func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return strings.ContainsRune(" ._-[]()+\r\n", r) })
}

// pick choisit le sous-titre : sans malentendants d'abord, puis le même groupe
// de release, le nom le plus proche du fichier, et enfin le plus complet.
func pick(items []Subtitle, lang, filename string, includeAI bool) *Subtitle {
	want := tokens(filename)
	group := ""
	if stem := tokens(strings.TrimSuffix(filename, filepath.Ext(filename))); len(stem) > 0 {
		group = stem[len(stem)-1]
	}
	score := func(s Subtitle) [4]int {
		plain := 0
		if !s.HearingImpaired {
			plain = 1
		}
		sameGroup, shared := 0, 0
		if slices.Contains(tokens(s.ReleaseName), group) {
			sameGroup = 1
		}
		for _, t := range tokens(s.ReleaseName) {
			if slices.Contains(want, t) {
				shared++
			}
		}
		return [4]int{plain, sameGroup, shared, s.Cues}
	}
	var best *Subtitle
	for i := range items {
		s := items[i]
		if s.Language != lang || !subExt["."+s.Format] || (!includeAI && s.AI != nil) {
			continue
		}
		if best == nil {
			best = &items[i]
			continue
		}
		a, b := score(s), score(*best)
		if slices.Compare(a[:], b[:]) > 0 {
			best = &items[i]
		}
	}
	return best
}

func normalize(s string) string { return strings.Join(tokens(strings.ReplaceAll(s, ":", " ")), " ") }

// plausible refuse les correspondances douteuses : mieux vaut aucun sous-titre
// que celui d'un autre film.
func plausible(v Video, l *Lookup, minScore float64) bool {
	movie := v.Season < 0
	if l.Match.Score < minScore || (l.Title.MediaType == "movie") != movie {
		return false
	}
	if v.Year != 0 && l.Title.Year != 0 && (v.Year-l.Title.Year > 1 || l.Title.Year-v.Year > 1) {
		return false
	}
	return true
}

func find(ctx context.Context, c *Client, v Video, langs []string) (*Lookup, error) {
	q := url.Values{"lang": {strings.Join(langs, ",")}, "limit": {"100"}}
	if v.Season < 0 {
		// Par nom de release, qui privilégie la bonne synchronisation…
		q.Set("release", strings.TrimSuffix(filepath.Base(v.Path), filepath.Ext(v.Path)))
		l, err := c.Lookup(ctx, "/v1/by-releasename", q)
		if err == nil && plausible(v, l, 0.6) && (v.Year != 0 || normalize(l.Title.Name) == normalize(v.Title)) {
			return l, nil
		}
		if err != nil && !errors.Is(err, errNotFound) {
			return nil, err
		}
		q.Del("release")
	}
	if v.Title == "" {
		return nil, errNotFound
	}
	// … sinon par titre ; le suffixe SxxEyy désigne l'épisode sans ambiguïté.
	kind, title := "movie", v.Title
	if v.Season >= 0 {
		kind = "tv"
		title = fmt.Sprintf("%s S%02dE%02d", v.Title, v.Season, v.Episode)
	}
	q.Set("q", title)
	q.Set("type", kind)
	l, err := c.Lookup(ctx, "/v1/by-title", q)
	if err != nil {
		return nil, err
	}
	// Sans année dans le nom, seul un titre identique est accepté.
	if !plausible(v, l, 0.8) || (v.Year == 0 && normalize(l.Title.Name) != normalize(v.Title)) {
		return nil, errNotFound
	}
	return l, nil
}

// writeNew n'écrase jamais un fichier existant.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func Fetch(ctx context.Context, cfg Config, c *Client, logf func(string, ...any)) (Stats, error) {
	var st Stats
	stop := errors.New("maximum atteint")
	visit := func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			st.Errors++
			logf("lecture impossible", "chemin", path, "erreur", err)
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if strings.HasPrefix(name, ".") || extraDir[strings.ToLower(name)] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(name)
		if strings.HasPrefix(name, ".") || !videoExt[strings.ToLower(ext)] || extraRe.MatchString(strings.TrimSuffix(name, ext)) {
			return nil
		}
		st.Videos++
		var missing []string
		for _, l := range cfg.Languages {
			if !hasSubtitle(path, l) {
				missing = append(missing, l)
			}
		}
		if len(missing) == 0 {
			return nil
		}
		select { // courtoisie envers l'API
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}
		v := ParseVideo(path)
		// Une requête par langue : une langue très fournie ne masque pas les autres.
		for _, lang := range missing {
			found, err := find(ctx, c, v, []string{lang})
			var sub *Subtitle
			if err == nil {
				sub = pick(found.Subtitles.Items, lang, name, cfg.IncludeAI)
				if sub == nil {
					err = errNotFound
				}
			}
			var data []byte
			if err == nil {
				data, err = c.Download(ctx, sub.DownloadURL)
			}
			if err == nil {
				suffix := lang
				if lang == "pb" {
					suffix = "pt-BR"
				}
				if sub.HearingImpaired {
					suffix += ".hi"
				}
				target := strings.TrimSuffix(path, ext) + "." + suffix + "." + sub.Format
				err = writeNew(target, data)
				if err == nil {
					st.Downloaded++
					logf("sous-titre ajouté", "fichier", target)
				}
			}
			switch {
			case err == nil:
			case errors.Is(err, errRateLimited) || errors.Is(err, errBadKey):
				return err
			case errors.Is(err, errNotFound):
				st.NotFound++
			default:
				st.Errors++
				logf("échec", "video", path, "langue", lang, "erreur", err)
			}
			if st.Downloaded >= cfg.MaxDownloads {
				return stop
			}
		}
		return nil
	}
	for _, root := range cfg.MediaPaths {
		if _, err := os.Stat(root); err != nil {
			return st, fmt.Errorf("dossier média inaccessible : %w", err)
		}
		if err := filepath.WalkDir(root, visit); errors.Is(err, stop) {
			return st, nil
		} else if err != nil {
			return st, err
		}
	}
	return st, nil
}

var pause = 300 * time.Millisecond
