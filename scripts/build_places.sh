#!/usr/bin/env bash

#
# Builds api/internal/places/places.tsv.gz, 
# This is the town list consumed by places.go
#
# Uses GeoNames list of towns with 1k people or more, their regions and countries
# Output format: "latitude <tab> longitude <tab> region <tab> country"
# Data: GeoNames (https://www.geonames.org), CC BY 4.0
#

set -euo pipefail

cd "$(dirname "$0")/.."

OUT=api/internal/places/places.tsv.gz
BASE=https://download.geonames.org/export/dump

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

echo "==> Downloading from GeoNames"
curl -fsS -o "$TMP/cities1000.zip" "$BASE/cities1000.zip"
curl -fsS -o "$TMP/admin1CodesASCII.txt" "$BASE/admin1CodesASCII.txt"
curl -fsS -o "$TMP/countryInfo.txt" "$BASE/countryInfo.txt"
unzip -q -o "$TMP/cities1000.zip" -d "$TMP"

echo "==> Writing $OUT"
python3 - "$TMP" <<'PY' | gzip -9 -n > "$OUT"
import sys

tmp = sys.argv[1]

# Region names by code, ex. "MX.23" -> "Quintana Roo"
regions = {}
for line in open(f"{tmp}/admin1CodesASCII.txt", encoding="utf-8"):
    code, name = line.rstrip("\n").split("\t")[:2]
    regions[code] = name

# Country names by ISO code, ex. "MX" -> "Mexico". Comment lines start with #
countries = {}
for line in open(f"{tmp}/countryInfo.txt", encoding="utf-8"):
    if line.startswith("#"):
        continue
    fields = line.rstrip("\n").split("\t")
    countries[fields[0]] = fields[4]

# cities1000.txt columns: 4 latitude, 5 longitude, 8 country code, 10 admin1 code
rows = []
for line in open(f"{tmp}/cities1000.txt", encoding="utf-8"):
    f = line.rstrip("\n").split("\t")
    lat, lng, cc, admin1 = float(f[4]), float(f[5]), f[8], f[10]
    country = countries.get(cc, "")
    region = regions.get(f"{cc}.{admin1}", "")
    if country:
        rows.append((lat, lng, region, country))

# Sorted by latitude, so the lookup can jump straight to a band of latitudes. 3 decimals is about 100 m
rows.sort()
for lat, lng, region, country in rows:
    print(f"{lat:.3f}\t{lng:.3f}\t{region}\t{country}")
PY

echo "==> $(gzip -dc "$OUT" | wc -l | tr -d ' ') towns, $(du -h "$OUT" | cut -f1)"
