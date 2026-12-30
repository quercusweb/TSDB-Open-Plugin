# TheSubtitleDB subtitles for Silo and Jellyfin

This product uses the TSDB API but is not endorsed by or affiliated with TSDB. https://thesubtitledb.org

The API is free for non-commercial use. Without a key, downloads are limited to 500 per hour per IP.
An optional key can be created at https://thesubtitledb.org/account/keys

## Silo

Silo has no "subtitle provider" capability for plugins, so this one is a scheduled task that writes
`Movie.en.srt` next to the video and never overwrites a file.

1. Admin > Integrations > Plugins > Catalog > "Install from a file": upload
   `tsdb-silo-linux-amd64` (or `arm64`, depending on your server).
2. In the plugin settings, enter the media folders **as seen inside the container** and the
   languages (e.g. `en,fr`).
3. Media must be mounted read-write (no `:ro` in docker-compose).
4. Admin > Server > Scheduled Tasks: run the task, then rescan the library.

For a first try, use a single folder and a maximum of 5 downloads.

Limitations: subtitle tracks embedded in MKV files are not detected (an extra `.srt` may be added).
Timing is not guaranteed (no file hash matching), but Silo can sync a subtitle to the audio on
first playback.

Build: `cd silo && go test ./... && CGO_ENABLED=0 go build -o dist/tsdb-silo-linux-amd64 .`

## Jellyfin

Install from the plugin repository (once a release is published): Dashboard > Plugins >
Manage Repositories, add
`https://github.com/quercusweb/TSDB-Open-Plugin/releases/latest/download/manifest.json`,
install "TheSubtitleDB" and restart. Versions 10.11 and 12.4 are supported. The GitHub repository
must be public for Jellyfin to download from it.

Manual install (12.4):

    docker run --rm -v "$PWD":/src -w /src mcr.microsoft.com/dotnet/sdk:10.0 \
      dotnet publish jellyfin/Jellyfin.Plugin.Tsdb -c Release -o out

For 10.11, use the `sdk:9.0` image with `-p:JellyfinVersion=10.11.5 -p:PluginFramework=net9.0`.
Copy `out/Jellyfin.Plugin.Tsdb.dll` to `<config>/plugins/TheSubtitleDB/` and restart.

Then, in each library, enable "TheSubtitleDB" in the subtitle downloaders and uncheck
"Only download subtitles that are a perfect match".

## Publishing a release

Actions > release > "Run workflow" and enter the version (e.g. `0.1.0`), or push a `vX.Y.Z` tag.
The `release` workflow builds the Silo binaries, the Jellyfin archives and `manifest.json`.
