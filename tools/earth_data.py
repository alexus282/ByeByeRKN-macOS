"""Reduce Natural Earth GeoJSON to rings, label points and population weights.

Optional regeneration only. Use ne_50m_admin_0_countries.geojson and
ne_10m_populated_places_simple.geojson from the Natural Earth vector repo.
The application ships with the reduced data, no network fetch at runtime.
"""
import json
from pathlib import Path
import math
import sys

def reduce_ring(points):
    # Quantize to 0.05 degrees. Skip subpixel neighbours along the coastline.
    out = []
    previous = None
    for lon, lat in points:
        x, y = round((lon+180)*20), round((90-lat)*20)
        if previous is None or (x-previous[0])**2+(y-previous[1])**2 >= 5:
            out.extend((x, y))
            previous = (x, y)
    if out[-2:] == out[:2]:
        out = out[:-2]
    return out

def features(filename):
    return json.loads(Path(filename).read_text(encoding="utf-8"))["features"]

centers, rings, cities = {}, [], []
for f in features(sys.argv[1]):
    p = f["properties"]
    iso = p["ISO_A2_EH"]
    if len(iso) == 2 and p["LABEL_X"] is not None and (iso not in centers or p["ISO_A2"] == iso):
        centers[iso] = [round(p["LABEL_X"],2),round(p["LABEL_Y"],2)]
    g = f["geometry"]
    polygons = g["coordinates"] if g["type"]=="MultiPolygon" else [g["coordinates"]]
    for poly in polygons:
        for i, ring in enumerate(poly):
            line = reduce_ring(ring)
            if len(line)>=6:
                rings.append([1 if i else 0, *line])
for f in features(sys.argv[2]):
    lon, lat = f["geometry"]["coordinates"][:2]
    weight = max(0, min(10, round((math.log10(max(1000, f["properties"]["pop_max"]))-3)*2.5)))
    cities.extend([round((lon+180)*20),round((90-lat)*20),weight])
dest = Path(__file__).resolve().parents[1] / "cmd/app/earth.json"
dest.write_text(json.dumps(dict(centers=centers,rings=rings,cities=cities),
                           separators=(",",":"))+"\n",encoding="ascii")
