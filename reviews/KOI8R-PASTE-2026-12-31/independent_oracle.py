"""Print the body bytes used by terminal_koi8r_paste_test.go; no Go dependency."""
before, emoji, after = "привет", "🎉", "мир"
print("mixed", (before.encode("koi8-r") + emoji.encode("utf-8") + after.encode("koi8-r")).hex())
print("pure", (before + after).encode("koi8-r").hex())
print("identity", (before + emoji + after).encode("utf-8").hex())
