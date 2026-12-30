#!/bin/sh
# Construit les fichiers d'une version. Usage : release.sh X.Y.Z URL_DE_TÉLÉCHARGEMENT
set -eu
cd "$(dirname "$0")/.."
V=$1
export BASE_URL=$2
rm -rf out && mkdir -p out
for arch in amd64 arm64; do
  (cd silo && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.version=$V" -o "../out/tsdb-silo-linux-$arch" .)
done
# Numéros distincts : un serveur 12 voit les deux et doit prendre le plus élevé.
for target in "$V.0 10.11.5 net9.0" "$V.1 12.4.0 net10.0"; do
  set -- $target
  rm -rf jellyfin/Jellyfin.Plugin.Tsdb/bin jellyfin/Jellyfin.Plugin.Tsdb/obj
  dotnet publish jellyfin/Jellyfin.Plugin.Tsdb -c Release -o "out/build-$2" \
    -p:Version="$1" -p:JellyfinVersion="$2" -p:PluginFramework="$3"
  (cd "out/build-$2" && zip -q "../jellyfin-tsdb_$1.zip" Jellyfin.Plugin.Tsdb.dll)
  rm -rf "out/build-$2"
done
python3 scripts/jellyfin_manifest.py "$V"
