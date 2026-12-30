package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestParseVideo(t *testing.T) {
	for path, want := range map[string]Video{
		"/m/Inception.2010.1080p.BluRay.x264-REFiNED.mkv":   {Title: "Inception", Year: 2010, Season: -1, Episode: -1},
		"/m/2001 A Space Odyssey (1968).mkv":                {Title: "2001 A Space Odyssey", Year: 1968, Season: -1, Episode: -1},
		"/m/Breaking.Bad.S05E14.720p.HDTV.x264-IMMERSE.mkv": {Title: "Breaking Bad", Season: 5, Episode: 14},
		"/m/Fargo (2014)/Season 01/S01E02.mkv":              {Title: "Fargo", Year: 2014, Season: 1, Episode: 2},
		"/m/Kaamelott - 3x07 - Le titre.avi":                {Title: "Kaamelott", Season: 3, Episode: 7},
	} {
		got := ParseVideo(path)
		got.Path = ""
		if got != want {
			t.Errorf("%s: %+v, attendu %+v", path, got, want)
		}
	}
}

func TestFetch(t *testing.T) {
	pause = 0
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/by-releasename":
			fmt.Fprintf(w, `{"match":{"score":1},"title":{"name":"Inception","media_type":"movie","year":2010},"subtitles":{"items":[
			 {"language":"fr","format":"srt","cues":9999,"hearing_impaired":true,"download_url":"%[1]s/get/hi"},
			 {"language":"fr","format":"srt","cues":10,"ai":"translated","download_url":"%[1]s/get/ai"},
			 {"language":"fr","format":"srt","cues":5,"release_name":"Inception.2010","download_url":"%[1]s/get/ok"}]}}`, srv.URL)
		case "/get/ok":
			fmt.Fprint(w, "1\n00:00:01,000 --> 00:00:02,000\nBonjour\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Inception.2010.mkv"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "Inception.2010-sample.mkv"), nil, 0o644)
	c := NewClient("")
	c.Base = srv.URL
	cfg := Config{MediaPaths: []string{dir}, Languages: []string{"fr"}, MaxDownloads: 5}
	quiet := func(string, ...any) {}
	st, err := Fetch(context.Background(), cfg, c, quiet)
	if err != nil || st.Downloaded != 1 || st.Videos != 1 {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Inception.2010.fr.srt")); err != nil {
		t.Fatal(err)
	}
	// Deuxième passage : rien à refaire.
	if st, _ = Fetch(context.Background(), cfg, c, quiet); st.Downloaded != 0 || st.Errors != 0 {
		t.Fatalf("%+v", st)
	}
}

func TestDownloadRefusesForeignHost(t *testing.T) {
	if _, err := NewClient("k").Download(context.Background(), "https://evil.example/get/x"); err == nil {
		t.Fatal("URL étrangère acceptée")
	}
}

func TestWrongTitleRejected(t *testing.T) {
	l := &Lookup{}
	l.Match.Score, l.Title.MediaType, l.Title.Year = 0.14, "movie", 1967
	if plausible(Video{Year: 2019, Season: -1}, l, 0.6) {
		t.Fatal("faux positif accepté")
	}
}
