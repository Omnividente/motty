#!/usr/bin/env python3
"""Independent Pango itemizer probe for the three-family Fontconfig QA fixture.

Use distro Python with gi, Pango and PangoCairo typelibs; set FONTCONFIG_FILE
before starting the process. Pass the exact Motty source root as argv[1].
Does not read application settings, call the network, or create a window.
"""
import json
import os
from pathlib import Path
import re
import sys
import gi

gi.require_version("Pango", "1.0")
gi.require_version("PangoCairo", "1.0")
from gi.repository import Pango, PangoCairo

P, N, T = "DejaVu Sans Mono", "A Proof Control", "Z Proof Chosen"
line = "ABC Съешь ещё 漢字 | iIl1"
configs = {
    "system": ("monospace", N),
    "named": (P + ",monospace", N),
    "explicit-control": (P + "," + N + ",monospace", N),
    "selected": (P + "," + T + ",monospace", T),
}
if not os.environ.get("FONTCONFIG_FILE"):
    raise SystemExit("use the standalone fixture configuration")
source = Path(sys.argv[1]) / "internal/i18n"
contexts = {}
for lang in ("ru", "en"):
    fm = PangoCairo.FontMap.new()
    seen = {family.get_name() for family in fm.list_families()}
    # Pango may also expose generic aliases; no extra concrete family is allowed.
    assert seen - {"Sans", "Serif", "Monospace", "System-ui"} == {P, N, T}, seen
    ctx = fm.create_context()
    ctx.set_language(Pango.Language.from_string(lang))
    contexts[lang] = ctx
print(f"QA independent engine=Pango-{Pango.version_string()} concrete-families=3")

def desc(family, size):
    fd = Pango.FontDescription()
    fd.set_family(family)
    fd.set_absolute_size(size * Pango.SCALE)
    return fd

def providers(ctx, spec, text, size):
    layout = Pango.Layout.new(ctx)
    layout.set_font_description(desc(spec, size))
    layout.set_text(text, -1)
    assert layout.get_unknown_glyphs_count() == 0, "missing glyphs"
    encoded = text.encode("utf-8")
    allocated = [None] * len(encoded)
    it = layout.get_iter()
    while True:
        run = it.get_run_readonly()
        if run:
            item = run.item
            left, right = item.offset, item.offset + item.length
            assert 0 <= left < right <= len(encoded)
            assert all(value is None for value in allocated[left:right])
            allocated[left:right] = [item.analysis.font.describe().get_family()] * (right-left)
        if not it.next_run():
            break
    result, start = [], 0
    for ch in text:
        width = len(ch.encode("utf-8"))
        faces = allocated[start:start+width]
        assert len(set(faces)) == 1 and faces[0] is not None
        result.append(faces[0])
        start += width
    return result, layout.get_size()[0]

def sample(lang):
    data = (source / ({"ru": "russian.go", "en": "english.go"}[lang])).read_text()
    values = []
    for key in ("FontPickerSample", "FontPickerSampleSymbols"):
        matches = re.findall(r"^\s*"+key+r':\s*("(?:[^"\\]|\\.)*"),', data, re.M)
        assert len(matches) == 1, (key, len(matches))
        values.append(json.loads(matches[0]))
    return values

for lang, ctx in contexts.items():
    samples = sample(lang)
    for sz in (13, 18):
        for family in (P, N, T):
            actual = ctx.load_font(desc(family, sz))
            assert actual.describe().get_family() == family
            assert all(actual.has_char(ch) == (family != P) for ch in "漢字")
            assert all(actual.has_char(ch) == (family == P) for ch in "Съешьё")
            i, w = [providers(ctx, family, ch * 20, sz)[1] for ch in "iW"]
            assert (i == w) == (family == P), (family, i, w)
        for tag, (spec, han) in configs.items():
            fs, _ = providers(ctx, spec, line, sz)
            assert fs == [han if ch in "漢字" else P for ch in line]
        # Positive sensitivity: making the candidate primary steals Latin,
        # but not Cyrillic (the synthetic family doesn't contain it).
        swapped, _ = providers(ctx, T + "," + P + ",monospace", line, sz)
        assert all(f == T for ch, f in zip(line, swapped) if ch in "ABCiIl1漢字")
        assert all(f == P for ch, f in zip(line, swapped) if ch in "Съешьё")
        for value in samples:
            assert all(contexts[lang].load_font(desc(P, sz)).has_char(ch) for ch in value)
            fs, _ = providers(ctx, configs["selected"][0], value, sz)
            assert set(fs) == {P}
        print(f"QA independent lang={lang} size={sz} baseline-system=named=control:{N} selected-Han={T} other-runes={P} unknown=0 reversed-order-changes-Latin=true selected-preview-primary-only=2/2")
print("QA independent Pango itemization checks passed: 16 mixed-line stacks, 4 counterfactual reversals, 8 real-catalog preview lines (including shared symbols).")
