"""Compares the minimal stdin-to-stdout build with the expected files, using vega_common.py of PlantUML.
Usage: vega_min.py <PlantUML sources> <executable>"""
import collections, concurrent.futures as cf, os, re, subprocess, sys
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
bad = [r for r in results if r[1] not in ("pass", "skipped")]
print(collections.Counter(re.split("/", f)[0] for f, _, _ in bad).most_common(25))
for r in bad:
    print("\t".join(r))
