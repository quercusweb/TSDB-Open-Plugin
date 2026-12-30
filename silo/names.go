package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Video struct {
	Path, Title     string
	Year            int
	Season, Episode int // -1 pour un film
}

var (
	episodeRe = regexp.MustCompile(`(?i)\bs(\d{1,2})[ ._-]*e(\d{1,3})|\b(\d{1,2})x(\d{2,3})\b`)
	yearRe    = regexp.MustCompile(`\b(19\d\d|20\d\d)\b`)
	seasonRe  = regexp.MustCompile(`(?i)^(season|saison|s)[ ._-]*\d+$|^specials$`)
	noiseRe   = regexp.MustCompile(`(?i)\b(2160p|1080p|720p|480p|bluray|web-?dl|webrip|hdtv|dvdrip|bdrip|x26[45]|h\.?26[45]|hevc|multi|vostfr|truefrench|french)\b`)
)

func clean(s string) string {
	s = strings.NewReplacer(".", " ", "_", " ", "(", " ", ")", " ", "[", " ", "]", " ", "{", " ", "}", " ").Replace(s)
	return strings.Trim(strings.Join(strings.Fields(s), " "), " -")
}

// splitTitle sépare « Titre 2010 1080p … » en titre et année.
func splitTitle(s string) (string, int) {
	s = clean(s)
	// La dernière année qui n'est pas au début : « 2001 A Space Odyssey 1968 ».
	all := yearRe.FindAllStringIndex(s, -1)
	for i := len(all) - 1; i >= 0; i-- {
		if all[i][0] > 0 {
			year, _ := strconv.Atoi(s[all[i][0]:all[i][1]])
			return clean(s[:all[i][0]]), year
		}
	}
	if loc := noiseRe.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	return clean(s), 0
}

func ParseVideo(path string) Video {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	v := Video{Path: path, Season: -1, Episode: -1}
	m := episodeRe.FindStringSubmatchIndex(base)
	if m == nil {
		v.Title, v.Year = splitTitle(base)
		return v
	}
	num := func(a int) int {
		n, _ := strconv.Atoi(base[m[a]:m[a+1]])
		return n
	}
	if m[2] >= 0 {
		v.Season, v.Episode = num(2), num(4)
	} else {
		v.Season, v.Episode = num(6), num(8)
	}
	v.Title, v.Year = splitTitle(base[:m[0]])
	if v.Title == "" { // « S01E02.mkv » : le nom de la série est celui du dossier
		dir := filepath.Dir(path)
		if seasonRe.MatchString(filepath.Base(dir)) {
			dir = filepath.Dir(dir)
		}
		v.Title, v.Year = splitTitle(filepath.Base(dir))
	}
	return v
}
