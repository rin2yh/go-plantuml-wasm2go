"""PlantUML 本体の vega_common.py を使い、SVG を期待値と照合する。
使い方: python3 vega.py work/plantuml <go build ./vega で作った実行ファイル>
結果が vega_known.txt と違えば、終了コード 1 で終わる。"""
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
print(f"既知の差: {len(known) - len(changed)}")
if new:
    print(f"\n新しい差: {len(new)}")
    print(collections.Counter(f.split("/")[0] for f in new).most_common(25))
    for f in new:
        print("\t".join((f, *bad[f])))
if changed:
    print(f"\nvega_known.txt と結果が違う図: {len(changed)}")
    for f in changed:
        print(f"{f}\t{known[f]} -> {status.get(f, '図がない')}")
sys.exit(bool(new or changed))
