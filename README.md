<div align="center">

<img src="docs/banner.png" alt="TheSubtitleDB subtitle plugins for Jellyfin and Silo" width="100%">

<br>

[![build](https://github.com/quercusweb/TSDB-Open-Plugin/actions/workflows/build.yml/badge.svg)](https://github.com/quercusweb/TSDB-Open-Plugin/actions/workflows/build.yml)
![Jellyfin](https://img.shields.io/badge/Jellyfin-10.11%20%7C%2012.4-00A4DC?logo=jellyfin&logoColor=white)
![Silo](https://img.shields.io/badge/Silo-amd64%20%7C%20arm64-6366F1)
![License](https://img.shields.io/badge/license-MIT-22C55E)

**[Download](https://github.com/quercusweb/TSDB-Open-Plugin/releases/latest)** ·
**[Jellyfin](#-jellyfin)** ·
**[Silo](#-silo)** ·
**[Troubleshooting](#-troubleshooting)** ·
**[Development](#-development)**

</div>

---

## ✨ Features

| | Jellyfin | Silo |
|---|---|---|
| **How it works** | Subtitle provider, built into the search dialog | Scheduled task that fills in missing subtitles |
| **Matching** | IMDb / TMDB ID, then file name | Release name (movies), then title |
| **Languages** | Chosen in Jellyfin | Set in the plugin (e.g. `en,fr`) |
| **Release group preference** | ✅ | ✅ |
| **AI-generated subtitles** | Optional | Optional |
| **API key** | Optional | Optional |

## 🎬 Jellyfin

### Install

> [!NOTE]
> Installing from the plugin repository requires this GitHub repository to be public.
> Otherwise, use the manual install below.

1. Open **Dashboard → Plugins → Manage Repositories** and add:
   ```
   https://github.com/quercusweb/TSDB-Open-Plugin/releases/latest/download/manifest.json
   ```
2. Install **TheSubtitleDB** and restart Jellyfin.
3. In each library, enable **TheSubtitleDB** under subtitle downloaders and select your
   download languages.

> [!TIP]
> *Only download subtitles that are a perfect match* is checked by default. The plugin then only
> offers subtitles whose release name matches your file name (ignoring case, punctuation and year).
> **If your files are renamed** (e.g. `Movie (2010).mkv`), uncheck it.

<details>
<summary><b>Manual install</b></summary>

<br>

Download the archive for your server from the
[latest release](https://github.com/quercusweb/TSDB-Open-Plugin/releases/latest)
(`.0` is for Jellyfin 10.11, `.1` for 12.4), extract `Jellyfin.Plugin.Tsdb.dll` into
`<config>/plugins/TheSubtitleDB/` and restart. Then follow step 3 above.

</details>

## 📦 Silo

> [!IMPORTANT]
> Your media folders must be mounted **read-write** (no `:ro` in docker-compose).

1. Download `tsdb-silo-linux-amd64` (or `arm64`) from the
   [latest release](https://github.com/quercusweb/TSDB-Open-Plugin/releases/latest).
2. Upload it in **Admin → Integrations → Plugins → Catalog → Install from a file**.
3. In the plugin settings, enter your media folders **as seen inside the container** and your languages.
4. Run the task in **Admin → Server → Scheduled Tasks**, then rescan the library.

> [!TIP]
> For a first try, use a single folder and a maximum of 5 downloads.

Subtitles are written next to the video (`Movie.en.srt`). **Existing files are never overwritten.**
Silo has no subtitle provider capability for plugins, hence the scheduled task.

<details>
<summary><b>Limitations</b></summary>

<br>

- Subtitle tracks embedded in MKV files are not detected, so an extra `.srt` may be added.
- Timing is not guaranteed (no file hash matching). Silo can sync a subtitle to the audio on first playback.

</details>

## 🩺 Troubleshooting

### Jellyfin: subtitles are found but not saved

The log shows `Permission denied` or `Access to the path ... is denied`: Jellyfin cannot write to
your media folder. The plugin cannot change this, because Jellyfin writes the file.

- **No access to the server's system** (Jellyfin admin account only): open **Dashboard → Libraries →
  ⋮ → Manage Library** and uncheck **Save subtitles into media folders**. Subtitles are then kept in
  Jellyfin's own metadata folder. Other apps reading your media folders will not see them.
- **Access to the server:** give the Jellyfin user (or group) write access to the media folders.
  With Docker, also make sure the media volume is not mounted `:ro`.

### Jellyfin: nothing is downloaded automatically

- Select the subtitle download languages in each library.
- A video that already has subtitles in that language is skipped.
- Check the *perfect match* and *skip if...* options of the library.

### Silo: no `.srt` file appears

The plugin always writes next to the video, so the media folders must be writable. If you cannot
change this yourself, ask the server administrator.

## 🔑 API limits

Without a key, downloads are limited to **500 per hour per IP**.
A free [personal key](https://thesubtitledb.org/account/keys) raises the limit.
The API is free for **non-commercial use**.

## 🛠 Development

```bash
# Silo
cd silo
go test ./...
CGO_ENABLED=0 go build -o dist/tsdb-silo-linux-amd64 .
```

```bash
# Jellyfin 12.4
dotnet publish jellyfin/Jellyfin.Plugin.Tsdb -c Release -o out

# Jellyfin 10.11
dotnet publish jellyfin/Jellyfin.Plugin.Tsdb -c Release -o out \
  -p:JellyfinVersion=10.11.5 -p:PluginFramework=net9.0
```

**Publishing a release:** add a `## X.Y.Z` section to `CHANGELOG.md` (one dash per change), then
**Actions → release → Run workflow** and enter the version (e.g. `0.1.1`),
or push a `vX.Y.Z` tag.

---

<div align="center">

<sub>This product uses the TSDB API but is not endorsed by or affiliated with TSDB.<br>
<a href="https://thesubtitledb.org">thesubtitledb.org</a></sub>

</div>
