#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, pink/violet neon, glass cards,
pills, big numbers and the descending weekly volume-cap staircase.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CAPS = [80, 76, 71, 67, 63, 59, 54, 50]
COLORS = [(244, 114, 182), (236, 72, 153), (232, 121, 249), (217, 70, 239),
          (192, 132, 252), (168, 85, 247), (139, 92, 246), (124, 58, 237)]


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (20, 8, 29))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(20 + 14 * y / H), int(8 + 4 * y / H), int(29 + 22 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=(236, 72, 153, 52))
    d.ellipse([800, 420, 1380, 920], fill=(124, 58, 237, 48))
    # top pills
    d.rounded_rectangle([48, 36, 520, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1144 · Hearing Plan", font=font(26, True), fill=(253, 242, 248))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=(217, 70, 239) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(255, 255, 255) if i == 0 else (251, 207, 232))
    d.text((52, 118), "Volume staircase — only down, never up", font=font(30, True), fill=(253, 242, 248))
    # hero glass panel with descending staircase
    d.rounded_rectangle([48, 180, 760, 690], 32, fill=(255, 255, 255, 16), outline=(255, 255, 255, 50), width=2)
    base, top = 620, 250
    active = int(t * len(CAPS)) % len(CAPS)
    for i, cap in enumerate(CAPS):
        x = 84 + i * 82
        h = (base - top) * cap / 100 * (0.55 + 0.45 * min(1.0, t * 1.6)) if i > active else (base - top) * cap / 100
        col = COLORS[i] + (255 if i == active else 215,)
        d.rounded_rectangle([x, base - h, x + 62, base], 12, fill=col)
        if i == active:
            d.rounded_rectangle([x - 4, base - h - 4, x + 66, base + 4], 14, outline=(250, 204, 21, 255), width=3)
        d.text((x + 4, base - h - 34), f"{cap}%", font=font(19, True), fill=(255, 255, 255))
        d.text((x + 12, base + 12), f"W{i + 1}", font=font(18, True), fill=(249, 168, 212))
        if (i + 1) % 4 == 0:
            d.text((x + 20, base - h - 62), "★", font=font(22, True), fill=(250, 204, 21))
    d.line([(70, base), (740, base)], fill=(244, 114, 182, 180), width=3)
    # side KPI cards
    cards = [("SESSIONS", "56"), ("TOTAL MINUTES", "2520"), ("AVG WEEKLY DROP", "4.29%"), ("QUIET PAUSE EVERY", "15 min")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 128
        d.rounded_rectangle([792, y, 1152, y + 108], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
        d.text((820, y + 16), lab, font=font(17, True), fill=(249, 168, 212))
        d.text((820, y + 44), val, font=font(38, True), fill=(255, 255, 255))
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
