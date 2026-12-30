"""Writes out/manifest.json, a plugin repository Jellyfin can read."""
import datetime
import hashlib
import json
import os
import sys

version, base = sys.argv[1], os.environ["BASE_URL"].rstrip("/")
now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def entry(build, abi):
    name = f"jellyfin-tsdb_{version}.{build}.zip"
    with open(f"out/{name}", "rb") as f:
        md5 = hashlib.md5(f.read()).hexdigest()
    return {"version": f"{version}.{build}", "targetAbi": abi, "sourceUrl": f"{base}/{name}",
            "checksum": md5, "timestamp": now, "changelog": f"Version {version}"}


with open("out/manifest.json", "w", encoding="utf-8") as f:
    json.dump([{
        "guid": "7c1f4b0e-3a52-4d8e-9b61-2f0a8c5d9e47",
        "name": "TheSubtitleDB",
        "overview": "Subtitles from thesubtitledb.org.",
        "description": "This product uses the TSDB API but is not endorsed by or affiliated with TSDB.",
        "owner": "quercusweb",
        "category": "Subtitles",
        "imageUrl": "https://raw.githubusercontent.com/quercusweb/TSDB-Open-Plugin/main/docs/jellyfin-plugin.png",
        "versions": [entry(1, "12.4.0.0"), entry(0, "10.11.0.0")],
    }], f, indent=2, ensure_ascii=False)
