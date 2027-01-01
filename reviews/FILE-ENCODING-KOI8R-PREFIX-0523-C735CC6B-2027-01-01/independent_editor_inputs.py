"""Generate alternate synthetic input for runtime/qa_prefix_editor_test.go only."""
from pathlib import Path
import subprocess
import sys
out = Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=True)
line = "# The editor reads a section from the document and shows the result in the current window.\n"
length = 40 << 10
header = line * (length // len(line)) + "-" * (length % len(line) - 1) + "\n"
assert len(header) == length
body = ("С утра в читальном зале проверили каталог.\r\n"
        "Поля рукописи подписаны карандашом, чтобы позднее исправить номер.\r"
        "На следующей странице напечатали новое расписание и список книг.\n") * 12
for name, text, high in [
    ("koi-long", header + body, length),
    ("koi-before-boundary", header[:32767] + "я" + header[32768:] + body, 32767),
]:
    data = subprocess.run(["iconv", "-f", "UTF-8", "-t", "KOI8-R"],
                          input=text.encode("utf-8"), stdout=subprocess.PIPE, check=True).stdout
    assert next(i for i, b in enumerate(data) if b >= 128) == high
    (out / (name + ".bin")).write_bytes(data)
    val = text.replace("\r\n", "\n").replace("\r", "\n")
    (out / (name + ".utf8")).write_bytes(val.encode("utf-8"))
