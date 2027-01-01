"""Generate synthetic file-editor cases; Python's codecs provide the byte oracle."""
import base64, json, pathlib, sys
root = pathlib.Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=True)
paragraph = (
    "В начале января в мастерскую привезли новые приборы. Дежурная проверила журнал, "
    "сверила показания и записала результат карандашом.\r\n"
    "Утром ребята открыли карту района: у старого моста лежал снег, "
    "а за рекой уже виднелись крыши.\n"
    "Вечером инженер включил лампу, нашёл нужную строку в таблице "
    "и ещё раз уточнил, где хранится запасной ключ.\r\n"
    "Разные окончания строк оставлены намеренно.\n"
)
# Truncate an ordinary synthetic ASCII key/value listing to exactly 40 KiB;
# retain a final LF separating it from Russian text.
header = "".join(f"field_{i:05d} = {i % 97:02d}; # sample setting\n" for i in range(1500))[:40959]+"\n"
assert len(header) == 40960 and header.isascii()
def sparse(n): return header[:n] + "Я" + header[n:] + paragraph
cases = [
    ("ascii", header, "ascii", "", "UTF-8"),
    ("utf8-long", header+paragraph, "utf-8", "", "UTF-8"),
    ("koi-short", "Ключ\r\n", "koi8-r", "", "KOI8-R"),
    ("koi-paragraph", paragraph, "koi8-r", "", "KOI8-R"),
    ("koi-long", header+paragraph, "koi8-r", "", "KOI8-R"),
    ("koi-before-boundary", sparse(32767), "koi8-r", "", "KOI8-R"),
    ("koi-at-boundary", sparse(32768), "koi8-r", "", "KOI8-R"),
    ("koi-long-host-koi", header+paragraph, "koi8-r", "KOI8-R", "KOI8-R"),
    ("koi-before-host-koi", sparse(32767), "koi8-r", "KOI8-R", "KOI8-R"),
    ("koi-long-host-utf8", header+paragraph, "koi8-r", "UTF-8", "KOI8-R"),
    # A configured single-byte charset can be byte-reversible but semantically
    # wrong for this file. This is a precedence control, not an auto guess.
    ("koi-long-host-latin1", header+paragraph, "koi8-r", "ISO-8859-1", "KOI8-R"),
]
for name,value,codec,preferred,encoding in cases:
    (root/(name+".bin")).write_bytes(value.encode(codec))
    normals=value.replace("\r\n","\n").replace("\r","\n")
    (root/(name+".utf8")).write_bytes(normals.encode("utf-8"))
metadata=[dict(name=n,preferred=p,encoding=e) for n,v,c,p,e in cases]
(root/"cases.json").write_text(json.dumps(metadata), encoding="utf-8")
