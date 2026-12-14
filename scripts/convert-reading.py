#!/usr/bin/env python3
"""Build a clean reading-test file from a book PDF + its answer key + a hand-checked overrides file.

usage: python3 -I scripts/convert-reading.py resources/reading/cambridge-1.overrides.json

Needs poppler (pdftotext, pdftoppm). Writes <out> and figure PNGs next to it (paths in the overrides file).
Passages come from the PDF word positions (columns rebuilt, so side-by-side columns never interleave);
question groups are authored in the overrides file; answers come from the key and are expanded
("(re)pulped" -> pulped, repulped; "a//b" -> a, b; "will/may not" -> will not, may not).
"""
import html
import itertools
import json
import pathlib
import re
import subprocess
import sys

HEADER = re.compile(r"^(Practice Test \d|R?reading|Writing|General Training Module|Part (One|Two|Three)|\d{1,3})$")
WORD = re.compile(r'<word xMin="([\d.]+)" yMin="([\d.]+)" xMax="([\d.]+)" yMax="([\d.]+)">(.*?)</word>')
LETTER = re.compile(r"^([A-I]) (?=[A-Z“\"'‘])")
TFNG = {"T": "TRUE", "F": "FALSE", "NG": "NOT GIVEN"}
FIXED = {
    "tfng": [["TRUE", "if the statement is true"], ["FALSE", "if the statement is false"],
             ["NOT GIVEN", "if the information is not given in the passage"]],
    "ynng": [["YES", "if the statement agrees with the writer"], ["NO", "if the statement contradicts the writer"],
             ["NOT GIVEN", "if it is impossible to say what the writer thinks about this"]],
}


def words(pdf, page):
    out = subprocess.run(["pdftotext", "-f", str(page), "-l", str(page), "-bbox", pdf, "-"],
                         capture_output=True, text=True, check=True).stdout
    return [(float(a), float(b), float(c), float(d), html.unescape(t)) for a, b, c, d, t in WORD.findall(out)]


def lines(ws):
    """Group words into lines (same baseline), top to bottom: (y, x of first word, text)."""
    out = []
    for w in sorted(ws, key=lambda w: (w[1], w[0])):
        if out and abs(out[-1][0] - w[1]) < 4:
            out[-1][1].append(w)
        else:
            out.append([w[1], [w]])
    return [(y, min(w[0] for w in ws_), " ".join(t for *_, t in sorted(ws_, key=lambda w: w[0]))) for y, ws_ in out]


def page_lines(pdf, spec):
    """Lines of one page in reading order: column by column, inside [top, bottom)."""
    spec = {"page": spec} if isinstance(spec, int) else spec
    ws = [w for w in words(pdf, spec["page"]) if w[1] < spec.get("bottom", 650)]
    cuts = [0, *spec.get("columns", [270]), 1e9]
    tops = spec.get("top", 45)
    tops = tops if isinstance(tops, list) else [tops] * (len(cuts) - 1)  # per-column top: title spans one column
    out = []
    for lo, hi, top in zip(cuts, cuts[1:], tops):
        col = lines([w for w in ws if lo <= w[0] < hi and w[1] >= top])
        left = min((x for _, x, _ in col), default=0)
        # indent=True: an indented first line starts a paragraph (pages without blank lines between them)
        out += [(y, spec.get("indent") and x > left + 6, t) for y, x, t in col]
    return out


def join(prev, line):
    if prev.endswith("-") and not prev.endswith(" -") and line[:1].islower():
        return prev + line  # re-join a word hyphenated across lines ("fire-" + "lighting")
    return prev + " " + line


def paragraphs(pdf, part, typos):
    """Rebuild paragraphs: a new one starts after a vertical gap, a heading, or a paragraph letter."""
    heads = part.get("headings", [])
    paras, prev_y, gap = [], None, part.get("gap", 16)
    for spec in part["pages"]:
        prev_y = None
        for y, indented, text in page_lines(pdf, spec):
            if HEADER.match(text) or any(re.search(d, text) for d in part.get("drop", [])):
                continue
            if paras and paras[-1]["heading"] and any(h.startswith(paras[-1]["text"] + " " + text) for h in heads):
                paras[-1]["text"] += " " + text  # heading printed over several lines
                prev_y = y
                continue
            forced = indented or any(text.startswith(b) for b in part.get("breaks", []))
            new = prev_y is None or y - prev_y > gap or forced or LETTER.match(text) or any(text.startswith(h) for h in heads)
            if paras and paras[-1]["heading"]:
                new = True
            if new and not forced and paras and not paras[-1]["heading"] and not re.search(r"[.!?:”’\"')]$", paras[-1]["text"]) \
                    and not LETTER.match(text) and not any(text.startswith(h) for h in heads):
                new = False  # sentence runs on into the next column or page
            if new:
                paras.append({"text": text, "heading": False})
            else:
                paras[-1]["text"] = join(paras[-1]["text"], text)
            for h in heads:  # split "Luggage We ask you..." into heading + paragraph
                t = paras[-1]["text"]
                if t.startswith(h) and len(t) > len(h) and paras[-1]["heading"] is False:
                    paras[-1] = {"text": h, "heading": True}
                    paras.append({"text": t[len(h):].strip(), "heading": False})
                elif t == h:
                    paras[-1]["heading"] = True
            prev_y = y
    out, unused = [], [bad for bad, _ in part.get("fix", [])]
    for p in paras:
        text = re.sub(r"(\w)”(\w)", r"\1’\2", p["text"])  # OCR closing quote used as apostrophe: It”s
        for bad, good in typos.items():
            text = re.sub(rf"(?<!\w){re.escape(bad)}(?!\w)", good, text)
        for bad, good in part.get("fix", []):
            if bad in text:
                text = text.replace(bad, good)
                unused = [u for u in unused if u != bad]
        m = LETTER.match(text)
        para = {"text": text}
        if m and not p["heading"] and not any(text.startswith(n) for n in part.get("nolabel", [])):
            para = {"label": m[1], "text": text[2:]}
        if p["heading"]:
            para["heading"] = True
            if m:
                para.update(label=m[1], text=text[2:])
        out.append(para)
    if unused:
        sys.exit(f"{part['source']}: fix text not found (stale override?): {unused}")
    return out


def expand(key):
    """All accepted spellings of one key entry."""
    out = []
    for alt in key.split("//"):
        alt = alt.strip()
        opts = [""]
        for tok in re.split(r"(\([^)]*\))", alt):  # "(re)pulped": optional parts
            if tok.startswith("("):
                opts = [o + v for o in opts for v in ("", tok[1:-1])]
            else:
                opts = [o + tok for o in opts]
        for o in opts:
            toks = [t.split("/") for t in o.split()]  # "will/may not survive": per-word alternatives
            out += [" ".join(c) for c in itertools.product(*toks)]
    seen = []
    for o in (re.sub(r"\s+", " ", o).strip() for o in out):
        if o and o not in seen:
            seen.append(o)
    return seen


def answers(q, kind, typ, override):
    if override is not None:
        return override
    key = q["answer_as_printed_in_key"]
    if kind in ("tfng", "ynng"):
        k = re.sub(r"\s*\(.*\)$", "", key).strip()
        return [TFNG.get(k, k)]
    if typ in ("gap", "short"):
        return expand(key)
    return [key.strip()]


def crop(pdf, fig, out):
    x, y, w, h = fig["box"]  # PDF points; render at 2x (144 dpi)
    s = 2
    subprocess.run(["pdftoppm", "-png", "-singlefile", "-r", str(72 * s), "-f", str(fig["page"]), "-l", str(fig["page"]),
                    "-x", str(int(x * s)), "-y", str(int(y * s)), "-W", str(int(w * s)), "-H", str(int(h * s)),
                    pdf, str(out.with_suffix(""))], check=True)


def build(cfg, root):
    pdf = str(root / cfg["pdf"])
    key = {p["id"]: p for p in json.loads((root / cfg["key"]).read_text())["passages"]}
    img_dir = root / cfg["out"].rsplit("/", 1)[0] / "img"
    img_dir.mkdir(parents=True, exist_ok=True)
    tests = []
    for t in cfg["tests"]:
        parts = []
        for part in t["parts"]:
            src = key[part["source"]]
            qs = {q["number"]: q for q in src["questions"]}
            groups = []
            for g in part["groups"]:
                a, b = g["range"]
                kind = g["kind"]
                group = {k: v for k, v in g.items() if k not in ("questions", "image", "answers")}
                # type = how it is answered (choice chips, per-question MCQ, pick-N, gap in text/table, short text)
                group.setdefault("type", {"mcq": "mcq", "multi": "multi", "short": "short", "sentence": "short"}.get(kind, "choice"))
                if kind in FIXED:
                    group.setdefault("options", [{"key": k, "text": v} for k, v in FIXED[kind]])
                if isinstance(group.get("options"), dict):
                    group["options"] = [{"key": k, "text": v} for k, v in group["options"].items()]
                elif group.get("options") and isinstance(group["options"][0], str):  # word box
                    group["options"] = [{"key": w} for w in group["options"]]
                if "image" in g:
                    name = f"{t['id']}-q{a}.png"
                    crop(pdf, g["image"], img_dir / name)
                    group["image"] = name
                group["questions"] = []
                for n in range(a, b + 1):
                    item = g.get("questions", {}).get(str(n), {})
                    item = {"text": item} if isinstance(item, str) else dict(item)
                    if isinstance(item.get("options"), dict):
                        item["options"] = [{"key": k, "text": v} for k, v in item["options"].items()]
                    item = {"n": n, **item, "answer": answers(qs[n], kind, group["type"], g.get("answers", {}).get(str(n)))}
                    group["questions"].append(item)
                groups.append(group)
            parts.append({"title": part.get("title", src["title"]),
                          "paragraphs": paragraphs(pdf, part, cfg.get("typos", {})), "groups": groups})
        tests.append({"id": t["id"], "title": t["title"], "module": t["module"], "parts": parts})
    return {"book": cfg["book"], "tests": tests}


def main():
    cfg_path = pathlib.Path(sys.argv[1])
    root = pathlib.Path(__file__).resolve().parent.parent
    cfg = json.loads(cfg_path.read_text())
    data = build(cfg, root)
    (root / cfg["out"]).write_text(json.dumps(data, ensure_ascii=False, indent=1) + "\n")
    n = sum(len(g["questions"]) for t in data["tests"] for p in t["parts"] for g in p["groups"])
    print(f"wrote {cfg['out']}: {len(data['tests'])} tests, {n} questions", file=sys.stderr)


if __name__ == "__main__":
    if sys.argv[1:2] == ["--self-test"]:
        assert expand("(re)pulped") == ["pulped", "repulped"]
        assert expand("will/may not survive//will/may/could become extinct") == [
            "will not survive", "may not survive", "will become extinct", "may become extinct", "could become extinct"]
        assert expand("(it has) double(d)//doubling") == ["double", "doubled", "it has double", "it has doubled", "doubling"]
        assert answers({"answer_as_printed_in_key": "NG (NOT GIVEN)"}, "tfng", "choice", None) == ["NOT GIVEN"]
        assert join("fire-", "lighting") == "fire-lighting" and join("end.", "Next") == "end. Next"
        print("ok")
    else:
        main()
