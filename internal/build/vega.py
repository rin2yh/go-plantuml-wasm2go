"""Compares the SVG with the expected files, using vega_common.py of PlantUML.
Usage: python3 vega.py work/plantuml <executable made by go build ./vega>
Exits with 1 if the results differ from vega_known.txt."""
import collections, concurrent.futures as cf, os, subprocess, sys
import xml.etree.ElementTree as ET
sys.dont_write_bytecode = True
sys.path.insert(0, sys.argv[1] + "/tools/vega-engines")
import vega_common as vc

EXE = os.path.abspath(sys.argv[2])

def run(puml):
    result, header, _ = vc.check_header(puml, "c", {"svg": None})
    if header is None:
        return result["file"], "skipped", result["message"]
    args = [EXE, "--svg-vega"]
    if vc.is_dark(header):
        args.append("--dark-mode")
    if vc.decimal_of(header) is not None:
        args += ["--decimal", str(vc.decimal_of(header))]
    source = "\n".join(vc.source_lines(puml)) + "\n"
    try:
        p = subprocess.run(args, input=source.encode(), capture_output=True, cwd=puml.parent, timeout=60)
    except subprocess.TimeoutExpired:
        return result["file"], "timeout", ""
    if p.returncode:
        return result["file"], "error", p.stderr.decode(errors="replace")[:200]
    ref = vc.expected_files(puml, ".svg", 1)[0]
    if not ref.exists():
        return result["file"], "no reference", str(ref.name)
    try:
        same = vc.normalise_svg(p.stdout.decode()) == vc.normalise_svg(ref.read_text(encoding="utf-8"))
    except ET.ParseError as e:
        return result["file"], "bad xml", str(e)
    return result["file"], "pass" if same else "fail", "allow-failure" if result["allow_failure"] else ""

with cf.ThreadPoolExecutor(os.cpu_count()) as pool:
    results = list(pool.map(run, vc.list_tests()))
print(dict(collections.Counter(s for _, s, _ in results)))
bad = {f: (s, message) for f, s, message in results if s not in ("pass", "skipped")}
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "vega_known.txt"), encoding="utf-8") as f:
    known = dict(l.rstrip("\n").split("\t") for l in f if l.strip() and not l.startswith("#"))

new = [f for f in bad if f not in known]
changed = [f for f in known if f not in bad or bad[f][0] != known[f]]
status = {f: s for f, s, _ in results}
print(f"known differences: {len(known) - len(changed)}")
if new:
    print(f"\nnew differences: {len(new)}")
    print(collections.Counter(f.split("/")[0] for f in new).most_common(25))
    for f in new:
        print("\t".join((f, *bad[f])))
if changed:
    print(f"\ndiagrams whose result differs from vega_known.txt: {len(changed)}")
    for f in changed:
        print(f"{f}\t{known[f]} -> {status.get(f, 'no such diagram')}")
sys.exit(bool(new or changed))
