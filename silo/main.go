// Plugin Silo : télécharge les sous-titres manquants depuis thesubtitledb.org.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"sync"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	sdkruntime "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"
	"github.com/hashicorp/go-hclog"
)

//go:embed manifest.json
var manifestJSON []byte

var version = "0.1.0"

type task struct {
	pluginv1.UnimplementedScheduledTaskServer
	mu  sync.Mutex
	cfg Config
}

func (t *task) configure(_ context.Context, entries []*pluginv1.ConfigEntry) error {
	cfg := Config{Languages: []string{"fr"}, MaxDownloads: 200}
	for _, e := range entries {
		if e.GetKey() != "settings" {
			continue
		}
		m := e.GetValue().AsMap()
		if s, ok := m["media_paths"].(string); ok {
			for _, line := range strings.Split(s, "\n") {
				if p := strings.TrimSpace(line); p != "" {
					cfg.MediaPaths = append(cfg.MediaPaths, p)
				}
			}
		}
		if s, ok := m["languages"].(string); ok {
			if langs := parseLanguages(s); len(langs) > 0 {
				cfg.Languages = langs
			}
		}
		cfg.APIKey, _ = m["api_key"].(string)
		cfg.IncludeAI, _ = m["include_ai"].(bool)
		if n, ok := m["max_downloads"].(float64); ok && n >= 1 {
			cfg.MaxDownloads = int(n)
		}
	}
	t.mu.Lock()
	t.cfg = cfg
	t.mu.Unlock()
	return nil
}

func (t *task) Run(ctx context.Context, _ *pluginv1.RunScheduledTaskRequest) (*pluginv1.RunScheduledTaskResponse, error) {
	t.mu.Lock()
	cfg := t.cfg
	t.mu.Unlock()
	if len(cfg.MediaPaths) == 0 {
		return nil, errors.New("aucun dossier média configuré")
	}
	log := hclog.Default()
	stats, err := Fetch(ctx, cfg, NewClient(cfg.APIKey), log.Info)
	log.Info("tsdb terminé", "videos", stats.Videos, "telecharges", stats.Downloaded, "introuvables", stats.NotFound, "erreurs", stats.Errors)
	if err != nil {
		return nil, fmt.Errorf("après %d téléchargement(s) : %w", stats.Downloaded, err)
	}
	return &pluginv1.RunScheduledTaskResponse{}, nil
}

func main() {
	t := &task{}
	sdkruntime.ServeManifestWithOptions(manifestJSON, version,
		sdkruntime.CapabilityServers{ScheduledTask: t},
		sdkruntime.WithConfigure(t.configure))
}
