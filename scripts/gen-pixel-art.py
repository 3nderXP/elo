#!/usr/bin/env python3
"""Generate the original pixel art used by the landing page.

Everything is drawn from code with fixed seeds, so the output is reproducible
and contains no Mojang texture. The hero sign is the one exception: it is cut
from assets/branding/banner.png using the alpha of banner-frame.png.

    python3 scripts/gen-pixel-art.py
"""
import math
import pathlib
import random

from PIL import Image

ROOT = pathlib.Path(__file__).resolve().parents[1]
BRAND = ROOT / "assets" / "branding"
OUT = ROOT / "site" / "assets" / "img"

DIRT = ["#8a6243", "#79553a", "#6b4a31", "#94704f", "#5c3f2a"]
STONE = ["#7d7a78", "#747170", "#6b6867", "#888482", "#5f5c5b"]
DEEP = ["#4b4a50", "#434248", "#3a393f", "#55545a", "#323137"]
GRASS = ["#5f9a3c", "#6dab45", "#528834", "#7ab850", "#47782d"]
LEAF = ["#3f7426", "#4a842d", "#34631f", "#559234", "#2a5219"]
BARK = ["#5b4329", "#4d3822", "#69502f", "#41301d"]
PLANK = ["#3d2c20", "#38281d", "#42301f", "#34251b"]
OAK = ["#a67c4a", "#9a7042", "#b38a55", "#8c643a"]


def rgb(value, shade=1.0):
    value = value.lstrip("#")
    return tuple(min(255, int(int(value[i:i + 2], 16) * shade)) for i in (0, 2, 4)) + (255,)


def block(palette, seed, shade=1.0, size=16, run=2):
    """Speckled tile: short horizontal runs of a small palette."""
    rnd = random.Random(seed)
    img = Image.new("RGBA", (size, size))
    for y in range(size):
        x = 0
        while x < size:
            color = rgb(rnd.choice(palette + palette[:2]), shade)
            for _ in range(rnd.randint(1, run)):
                if x < size:
                    img.putpixel((x, y), color)
                    x += 1
    return img


def field(palette, seed, shade, blocks=4, run=2, ores=()):
    """Several distinct blocks per tile, so the repeat is hard to spot."""
    img = Image.new("RGBA", (16 * blocks, 16 * blocks))
    for by in range(blocks):
        for bx in range(blocks):
            tile = block(palette, seed + by * blocks + bx, shade, run=run)
            img.paste(tile, (bx * 16, by * 16))
    for index, (bx, by, color) in enumerate(ores):
        rnd = random.Random(seed + 900 + index)
        for cx, cy in ((4, 4), (10, 3), (7, 8), (3, 11), (11, 11)):
            for _ in range(5):
                x = bx * 16 + cx + rnd.randint(-1, 1)
                y = by * 16 + cy + rnd.randint(-1, 1)
                img.putpixel((x, y), rgb(color, shade * rnd.choice((0.8, 1.0, 1.25))))
    return img


def edge(upper, seed):
    """Ragged lower lip of a stratum, laid over the top of the next one."""
    rnd = random.Random(seed)
    img = Image.new("RGBA", (128, 16), (0, 0, 0, 0))
    x = 0
    while x < 128:
        width = rnd.choice((4, 6, 8, 10))
        depth = rnd.choice((3, 6, 8, 11, 14))
        for px in range(x, min(x + width, 128)):
            for y in range(depth):
                img.putpixel((px, y), upper.getpixel((px % upper.width, y)))
            img.putpixel((px, depth), (0, 0, 0, 110))
        x += width
    return img


def planks():
    img = Image.new("RGBA", (64, 32))
    rnd = random.Random(7)
    for row in range(4):
        base = rgb(PLANK[row])
        for y in range(8):
            x = 0
            while x < 64:
                shade = rnd.choice((0.94, 1.0, 1.0, 1.05))
                for _ in range(rnd.randint(4, 14)):
                    if x < 64:
                        color = tuple(int(c * shade) for c in base[:3]) + (255,)
                        img.putpixel((x, row * 8 + y), color)
                        x += 1
        for x in range(64):
            img.putpixel((x, row * 8 + 7), rgb("#271b13"))
        joint = (row * 23 + 9) % 64
        for y in range(7):
            img.putpixel((joint, row * 8 + y), rgb("#271b13"))
    return img


def frame():
    """72px nine-slice, 12px borders: chipped stone rails, oak corner blocks."""
    img = Image.new("RGBA", (72, 72), (0, 0, 0, 0))
    rnd = random.Random(21)
    black = rgb("#0d0a08")
    rail = ["#8b8380", "#7c7572", "#968e8a", "#6f6865"]
    for along in range(72):
        for depth in range(12):
            if depth in (0, 11):
                color = black
            elif depth == 1:
                color = rgb("#aaa29d")
            elif depth == 10:
                color = rgb("#534d4a")
            else:
                color = rgb(rail[(along // 5 + depth // 3 + rnd.randint(0, 1)) % 4])
            img.putpixel((along, depth), color)
            img.putpixel((71 - along, 71 - depth), color)
            img.putpixel((depth, 71 - along), color)
            img.putpixel((71 - depth, along), color)
    for ox, oy in ((0, 0), (60, 0), (0, 60), (60, 60)):
        for y in range(12):
            for x in range(12):
                ring = min(x, y, 11 - x, 11 - y)
                if ring == 0:
                    color = black
                elif ring == 1:
                    color = rgb("#c49a63" if x + y < 11 else "#7a5633")
                elif ring == 3:
                    color = rgb("#6b4a2c")
                else:
                    color = rgb(rnd.choice(OAK))
                img.putpixel((ox + x, oy + y), color)
    return img


def scene():
    """Hero landscape as three parallax layers, 640x200, seamless on x."""
    width, height = 640, 200
    back, middle, img = (Image.new("RGBA", (width, height), (0, 0, 0, 0)) for _ in range(3))
    rnd = random.Random(64)

    def wave(x, *parts):
        return sum(a * math.sin(2 * math.pi * f * x / width + p) for a, f, p in parts)

    def ridge(layer, step, base, parts, colors, seed):
        local = random.Random(seed)
        for x0 in range(0, width, step):
            top = int(base + wave(x0, *parts)) // step * step
            for y in range(max(top, 0), height):
                for x in range(x0, x0 + step):
                    lit = 1.12 if y < top + 2 else 1.0
                    layer.putpixel((x, y), rgb(local.choice(colors), lit))

    ridge(back, 8, 78, ((22, 2, 0.4), (14, 5, 1.9), (6, 11, 0.7)), ["#8791ab", "#828ca6", "#8c96af"], 1)
    ridge(middle, 8, 104, ((12, 3, 2.2), (8, 7, 0.3)), ["#5f8568", "#5a7f63", "#648a6c"], 2)

    tops = []
    for column in range(width // 16):
        tops.append(int(142 + wave(column * 16, (10, 1, 1.0), (9, 3, 0.2))) // 8 * 8)

    def tree(column, trunk):
        base = tops[column]
        cx = column * 16 + 8
        for y in range(base - trunk, base):
            for x in range(cx - 4, cx + 4):
                img.putpixel((x % width, y), rgb(BARK[(x + y // 5) % 4], 0.8 if x > cx + 1 else 1))
        for dy, half in ((0, 20), (8, 20), (16, 20), (24, 12), (32, 12)):
            for y in range(base - trunk + 8 - dy - 8, base - trunk + 8 - dy):
                for x in range(cx - half, cx + half):
                    if rnd.random() < 0.05:
                        continue
                    shade = 1.15 if dy >= 24 else (0.78 if dy == 0 else 1.0)
                    if 0 <= y:
                        img.putpixel((x % width, y), rgb(rnd.choice(LEAF), shade))

    for column, trunk in ((1, 34), (4, 26), (8, 30), (13, 22), (26, 24), (31, 34), (35, 28), (38, 32)):
        tree(column, trunk)

    dirt = field(DIRT, 100, 1.0)
    grass = field(GRASS, 200, 1.0)
    for column, top in enumerate(tops):
        for x in range(column * 16, column * 16 + 16):
            lip = top + 4 + rnd.randint(0, 3)
            for y in range(top, height):
                if y < lip:
                    color = grass.getpixel((x % 64, y % 64))
                    if y == top:
                        color = tuple(min(255, int(c * 1.2)) for c in color[:3]) + (255,)
                else:
                    # Sink into the baked shade of the first stratum, one step per half block.
                    level = max(0, (y - 160) // 8)
                    shade = max(0.42, 1.0 - 0.13 * level)
                    color = tuple(int(c * shade) for c in dirt.getpixel((x % 64, y % 64))[:3]) + (255,)
                img.putpixel((x, y), color)
        if rnd.random() < 0.6:
            for _ in range(6):
                x = column * 16 + rnd.randint(1, 14)
                for y in range(top - rnd.randint(2, 5), top):
                    img.putpixel((x, y), rgb(rnd.choice(GRASS)))
        if rnd.random() < 0.25:
            x = column * 16 + rnd.randint(3, 12)
            petal = rgb(rnd.choice(("#d8413a", "#f0c93c")))
            for y in range(top - 4, top):
                img.putpixel((x, y), rgb("#47782d"))
            for dx, dy in ((0, -6), (-1, -5), (1, -5), (0, -5), (0, -4)):
                img.putpixel((x + dx, top + dy), petal)
    return back, middle, img


def cart():
    """Minecart carrying a chest."""
    img = Image.new("RGBA", (28, 24), (0, 0, 0, 0))

    def box(x0, y0, x1, y1, color):
        for y in range(y0, y1):
            for x in range(x0, x1):
                img.putpixel((x, y), rgb(color))

    box(6, 0, 22, 12, "#15100c")
    box(7, 1, 21, 5, "#b98a4e")
    box(7, 6, 21, 12, "#a67c4a")
    box(13, 4, 15, 8, "#d8d3cf")
    box(1, 9, 27, 21, "#15100c")
    box(2, 10, 26, 20, "#7d7875")
    box(2, 10, 26, 12, "#b9b4b0")
    box(4, 13, 24, 18, "#5f5b58")
    box(2, 18, 26, 20, "#4a4644")
    for x in (4, 18):
        box(x, 19, x + 6, 24, "#15100c")
        box(x + 1, 20, x + 5, 23, "#8b8380")
        box(x + 2, 21, x + 4, 22, "#2b2826")
    return img


def rail():
    img = Image.new("RGBA", (16, 8), (0, 0, 0, 0))
    for x in range(16):
        for y, color in ((0, "#15100c"), (1, "#c9c3bf"), (2, "#8b8380"), (3, "#15100c")):
            img.putpixel((x, y), rgb(color))
    for x in range(4, 12):
        for y in range(4, 8):
            img.putpixel((x, y), rgb("#15100c" if x in (4, 11) or y == 7 else "#7a5633"))
    return img


def clouds():
    img = Image.new("RGBA", (512, 96), (0, 0, 0, 0))
    rnd = random.Random(12)
    for cx, cy, w in ((20, 12, 88), (170, 40, 64), (290, 8, 104), (430, 48, 56)):
        for bx in range(0, w, 8):
            top = cy + rnd.choice((0, 0, 8))
            for y in range(top, cy + 16):
                for x in range(cx + bx, cx + bx + 8):
                    color = "#ffffff" if y < cy + 11 else "#d3dfee"
                    img.putpixel((x % 512, y), rgb(color)[:3] + (225,))
    return img


ICONS = {
    "book": """
................
................
..kkkkkkkkkkk...
.krrrrrrrrrrrk..
.krRRRRRRRRRrk..
.krRyyyyyyyRrk..
.krRyRRRRRyRrk..
.krRyRRyRRyRrk..
.krRyRRRRRyRrk..
.krRyyyyyyyRrk..
.krRRRRRRRRRrk..
.krrrrrrrrrrrk..
.kwwwwwwwwwwwk..
.krrrrrrrrrrrk..
..kkkkkkkkkkk...
................""",
    "terminal": """
................
kkkkkkkkkkkkkkkk
kssssssssssssssk
ksddddddddddddsk
ksdgdddddddddDsk
ksddgddddddddDsk
ksdddgdddddddDsk
ksddgddddddddDsk
ksdgddggggdddDsk
ksddddddddddddsk
kssssssssssssssk
kkkkkkkkkkkkkkkk
......kSSk......
....kkSSSSkk....
....kkkkkkkk....
................""",
    "chest": """
................
.kkkkkkkkkkkkkk.
.koooooooooooOk.
.koooooooooooOk.
.koooooooooooOk.
.kOOOOOssOOOOOk.
.kkkkkkswkkkkkk.
.koooookskoooOk.
.kooooooSooooOk.
.koooooooooooOk.
.koooooooooooOk.
.koooooooooooOk.
.kOOOOOOOOOOOOk.
.kkkkkkkkkkkkkk.
................
................""",
    "shield": """
................
..kkkkkkkkkkkk..
..kssssssssssk..
..ksoooggooosk..
..ksoooggooosk..
..ksoooggooosk..
..ksggggggggsk..
..ksggggggggsk..
..ksoooggooosk..
..ksoooggooosk..
..kSsooggoosSk..
...kSsoggosSk...
....kSsggsSk....
.....kSssSk.....
......kkkk......
................""",
    "table": """
................
.kkkkkkkkkkkkkk.
.kOooOooOooOook.
.koOOoOOoOOoOok.
.kOooOooOooOook.
.kkkkkkkkkkkkkk.
.kooooooooooook.
.koskooooookSok.
.kosskoooookSok.
.kooskooooSSSok.
.koobkoooooSook.
.koobkooooobook.
.kOOOOOOOOOOOOk.
.kkkkkkkkkkkkkk.
................
................""",
    "sign": """
................
.kkkkkkkkkkkkkk.
.koooookkooooOk.
.kooookookoooOk.
.koooooookoooOk.
.kooooookooooOk.
.koooookoooooOk.
.koooooooooooOk.
.koooookoooooOk.
.kOOOOOOOOOOOOk.
.kkkkkkkkkkkkkk.
......kbbk......
......kbbk......
......kbbk......
......kbbk......
................""",
    "pickaxe": """
................
.....kkkkkk.....
....kcCCCCCkk...
.....kkkkcCCbk..
.........kbbCk..
........kbBkCCk.
.......kbBkkcCk.
......kbBk.kcCk.
.....kbBk..kcCk.
....kbBk...kcCk.
...kbBk....kcCk.
..kbBk......kk..
.kbBk...........
.kBk............
..k.............
................""",
}
KEY = {
    "k": "#15100c", "r": "#8a3226", "R": "#a8412f", "y": "#e8b339", "w": "#f1f3ee",
    "s": "#b9b4b0", "S": "#7d7875", "d": "#111713", "D": "#1b241d", "g": "#84a66a",
    "o": "#b98a4e", "O": "#8c643a", "b": "#7a5633", "B": "#523820", "c": "#2f9c93", "C": "#5fe0d3",
}


def icons():
    sheet = Image.new("RGBA", (16 * len(ICONS), 16), (0, 0, 0, 0))
    for index, art in enumerate(ICONS.values()):
        for y, line in enumerate(art.strip("\n").split("\n")):
            for x, char in enumerate(line[:16]):
                if char != ".":
                    sheet.putpixel((index * 16 + x, y), rgb(KEY[char]))
    return sheet


def sign():
    """High-resolution cut of the banner sign."""
    mask = Image.open(BRAND / "banner-frame.png").convert("RGBA").getchannel("A")
    left, top, right, bottom = mask.point(lambda a: 255 if a > 127 else 0).getbbox()
    art = Image.open(BRAND / "banner.png").convert("RGB").crop((256, 134, 1142, 592))
    alpha = mask.crop((left, top, right, bottom)).resize(art.size, Image.Resampling.BICUBIC)
    alpha = alpha.point(lambda a: 255 if a > 140 else 0)
    art = art.convert("RGBA")
    art.putalpha(alpha)
    return art.quantize(192, method=Image.Quantize.FASTOCTREE)


def save(image, name):
    image.save(OUT / name, optimize=True)
    print(f"{name}: {image.width}x{image.height}, {(OUT / name).stat().st_size} bytes")


def main():
    dirt = field(DIRT, 100, 0.42)
    stone = field(STONE, 300, 0.42, blocks=8, run=5, ores=((1, 2, "#d8af93"), (6, 5, "#2b2b2b")))
    deep = field(DEEP, 500, 0.55, blocks=8, run=6, ores=((6, 2, "#5fe0d3"), (1, 5, "#e0402f")))
    save(dirt, "tile-dirt.png")
    save(stone, "tile-stone.png")
    save(deep, "tile-deepslate.png")
    save(edge(dirt, 1), "edge-dirt.png")
    save(edge(stone, 2), "edge-stone.png")
    save(planks(), "tile-planks.png")
    save(block(STONE, 40, 1.0, run=4), "tile-button.png")
    save(frame(), "frame.png")
    for layer, name in zip(scene(), ("back", "middle", "front")):
        save(layer, f"scene-{name}.png")
    save(cart(), "cart.png")
    save(rail(), "rail.png")
    save(clouds(), "clouds.png")
    save(icons(), "icons.png")
    save(sign(), "sign.png")


if __name__ == "__main__":
    main()
