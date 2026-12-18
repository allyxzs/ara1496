#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, rose #fb7185 accent, and a
horizontal chain of sample-tube capsules linked by a dashed line.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#fb7185"
ACCENT2 = "#f43f5e"
AMBER = "#fbbf24"
RED = "#ef4444"
# (id, mass_g, priority, status) — the deterministic demo manifest
TUBES = [("T-01", 16.4, 5, "ready"), ("T-02", 15.1, 5, "ready"),
         ("T-03", 18.2, 4, "ready"), ("T-04", 14.6, 4, "ready"),
         ("T-06", 17.5, 3, "attention"), ("T-05", 13.8, 3, "attention"),
         ("T-07", 11.9, 2, "ready"), ("T-08", 12.3, 1, "blocked")]


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (20, 8, 16))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(20 + 14 * y / H), int(8 + 6 * y / H), int(16 + 10 * y / H)))
    d.ellipse([820, -260, 1380, 300], fill=hx(ACCENT) + (52,))
    d.ellipse([-220, 460, 340, 920], fill=hx("#f97316") + (40,))
    # Mars disc
    d.ellipse([1010, 96, 1130, 216], fill=(194, 65, 12, 255))
    d.ellipse([1040, 126, 1076, 162], fill=(154, 52, 18, 255))
    d.ellipse([1084, 168, 1112, 196], fill=(154, 52, 18, 255))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=hx(ACCENT) + (120,))
    d.text((72, 50), "ARA 1496 · Mars Sample Return", font=font(25, True), fill=(255, 241, 242))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 700 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(42, 10, 18) if i == 0 else (254, 205, 211))
    d.text((52, 118), "Sample tube chain · containment notes", font=font(30, True), fill=(255, 241, 242))
    # hero panel: the tube chain
    d.rounded_rectangle([48, 180, 1152, 520], 32, fill=(255, 255, 255, 14), outline=hx(ACCENT) + (110,), width=2)
    n = len(TUBES)
    slot = (1152 - 48 - 80) / n
    base_y, top_y = 452, 238
    for i, (tid, mass, prio, status) in enumerate(TUBES):
        cx = 48 + 40 + slot * i + slot / 2
        bob = int(5 * math.sin(t * 6.28 + i * 0.9))
        col = {"ready": ACCENT, "attention": AMBER, "blocked": RED}[status]
        if i < n - 1:  # dashed link to next tube
            x0, x1, ly = cx + 30, cx + slot - 30, base_y - 58
            x = x0
            while x < x1:
                d.line([(x, ly), (min(x + 9, x1), ly)], fill=hx(ACCENT) + (190,), width=4)
                x += 16
        w = 58
        x0, x1, y0, y1 = cx - w / 2, cx + w / 2, top_y + bob, base_y + bob
        d.rounded_rectangle([x0, y0, x1, y1], 29, fill=(63, 18, 32, 235), outline=hx(col), width=4)
        fill_h = (y1 - y0 - 26) * min(0.92, mass / 20) * (0.92 + 0.08 * t)
        d.rounded_rectangle([x0 + 5, y1 - 5 - fill_h, x1 - 5, y1 - 5], 24, fill=hx(ACCENT2) + (235,))
        d.rounded_rectangle([x0, y0, x1, y0 + 30], 15, fill=hx(col))
        d.text((cx - 24, y1 + 12), tid, font=font(21, True), fill=(255, 228, 230))
        d.text((cx - 30, y1 + 40), f"{mass:.1f} g P{prio}", font=font(17), fill=(253, 164, 175))
    # stage pills
    stages = ["Collect 100%", "Seal 75%", "Cache 63%", "Fetch 63%", "Ascend 63%", "Return 63%", "Containment 75%"]
    x = 52
    for i, s in enumerate(stages):
        w = 24 + len(s) * 11
        if x + w > 1152:
            break
        d.rounded_rectangle([x, 548, x + w, 592], 22,
                            fill=hx(ACCENT) if i == 0 else (255, 255, 255, 16),
                            outline=hx(ACCENT) + (130,))
        d.text((x + 14, 559), s, font=font(18, i == 0), fill=(42, 10, 18) if i == 0 else (254, 205, 211))
        x += w + 14
    # KPI cards
    cards = [("TOTAL MASS", "119.8 / 180 g"), ("SEALED", "75% · 6/8"), ("READY", "5/8"), ("ALERTS", "4")]
    for i, (lab, val) in enumerate(cards):
        x = 48 + i * 282
        d.rounded_rectangle([x, 620, x + 262, 716], 26, fill=(255, 255, 255, 16), outline=hx(ACCENT) + (90,))
        d.text((x + 24, 638), lab, font=font(17, True), fill=hx(ACCENT))
        d.text((x + 24, 664), val, font=font(32, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
