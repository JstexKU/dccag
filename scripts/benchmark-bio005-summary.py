import csv
import itertools
import re
import statistics
import sys
from pathlib import Path

out = Path(sys.argv[1])
labels = ("release", "pre005b", "phase01", "before-opt", "current")
units = ("ns/op", "B/op", "allocs/op", "frame-B", "csi/frame")
data = {}
for label in labels:
    themes = ("classic",) if label == "release" else ("classic", "dark-fantasy")
    scopes = ("map-1x", "view-1x") if label == "release" else ("map-1x", "map-2x", "view-1x", "view-2x")
    expected = {"/".join(p) for p in itertools.product(("rgb","256","16","mono"),themes,("120x40","320x75"),("partial","full"),scopes)}
    samples = {}
    for round_no in range(1,4):
        seen = set()
        for line in (out / f"{label}-{round_no}.txt").read_text().splitlines():
            if not line.startswith("BenchmarkBIO005/"):
                continue
            fields = line.split()
            key = re.sub(r"-\d+$", "", fields[0].removeprefix("BenchmarkBIO005/"))
            if key in seen:
                raise ValueError(f"duplicate {label}/{key}")
            seen.add(key)
            metrics = {unit: float(value) for value, unit in zip(fields[2::2], fields[3::2])}
            if not all(unit in metrics for unit in units):
                raise ValueError(f"missing metrics: {line}")
            samples.setdefault(key, []).append(metrics)
        if seen != expected:
            raise ValueError(f"{label} round {round_no}: missing {expected-seen}; extra {seen-expected}")
    data[label] = {key: {u: statistics.median(s[u] for s in rows) for u in units} for key, rows in samples.items()}
with (out / "medians.csv").open("w", newline="") as file:
    writer = csv.writer(file)
    writer.writerow(["version", "scenario", *units])
    for label in labels:
        for key, values in sorted(data[label].items()):
            writer.writerow([label, key, *(values[u] for u in units)])
with (out / "comparison.csv").open("w", newline="") as file:
    writer = csv.writer(file)
    writer.writerow(["baseline", "scenario", "baseline_ns/op", "current_ns/op", "delta_time_pct", "delta_B/op_pct", "delta_allocs_pct", "delta_frame_bytes", "delta_CSI"])
    for label in labels[:-1]:
        for key, base in sorted(data[label].items()):
            current = data["current"][key]
            pct = lambda u: round((current[u] / base[u] - 1) * 100, 2) if base[u] else ""
            writer.writerow([label, key, base["ns/op"], current["ns/op"], pct("ns/op"), pct("B/op"), pct("allocs/op"), current["frame-B"]-base["frame-B"], current["csi/frame"]-base["csi/frame"]])
print("Validated three samples per scenario:", {k: len(v) for k,v in data.items()})
print("Current vs previous, large full-fog-revealed 2x (ns/op):")
for key, current in sorted(data["current"].items()):
    if "/320x75/full/" in key and key.endswith("-2x"):
        base = data["before-opt"][key]
        print(key, f"before-opt={base['ns/op']:.0f} current={current['ns/op']:.0f} delta={(current['ns/op']/base['ns/op']-1)*100:+.1f}%")
