#!/usr/bin/env python3
"""Generate the original pixel art used by the landing page.

Everything is drawn from code with fixed seeds, so the output is reproducible
and contains no Mojang texture. The hero sign is the one exception: it is cut
from assets/branding/banner.png using the alpha of banner-frame.png.

    python3 scripts/gen-pixel-art.py

The page has two worlds: the Overworld in img/, and the End in img/end/ with the same
file names.
"""
import math
import pathlib
import random
import re

from PIL import Image

ROOT = pathlib.Path(__file__).resolve().parents[1]
BRAND = ROOT / "assets" / "branding"
OUT = ROOT / "site" / "assets" / "img"
PROGRAM = ROOT / "internal" / "tui"

DIRT = ["#8a6243", "#79553a", "#6b4a31", "#94704f", "#5c3f2a"]
STONE = ["#7d7a78", "#747170", "#6b6867", "#888482", "#5f5c5b"]
DEEP = ["#4b4a50", "#434248", "#3a393f", "#55545a", "#323137"]
GRASS = ["#5f9a3c", "#6dab45", "#528834", "#7ab850", "#47782d"]
LEAF = ["#3f7426", "#4a842d", "#34631f", "#559234", "#2a5219"]
BARK = ["#5b4329", "#4d3822", "#69502f", "#41301d"]
PLANK = ["#3d2c20", "#38281d", "#42301f", "#34251b"]
OAK = ["#a67c4a", "#9a7042", "#b38a55", "#8c643a"]

END_STONE = ["#dedba0", "#d3cf96", "#c8c48c", "#e6e3ac", "#b9b57c"]
PURPUR = ["#a97ba9", "#9c6e9c", "#b387b3", "#8f618f", "#a072a0"]
OBSIDIAN = ["#3b2f56", "#332849", "#43365f", "#2b2140", "#4a3c69"]
CHORUS = ["#7d5a86", "#8d6896", "#6d4c76"]
END_PLANK = ["#2a2139", "#251d33", "#2d243d", "#211a2e"]
PURPUR_LIT = ["#a67fad", "#9a73a1", "#b38cba", "#8c6594"]

OAK_FRAME = {
    "black": "#0d0a08", "rail": ["#8b8380", "#7c7572", "#968e8a", "#6f6865"], "rail_lit": "#aaa29d",
    "rail_low": "#534d4a", "corner": OAK, "corner_lit": "#c49a63", "corner_low": "#7a5633", "corner_inner": "#6b4a2c",
}
PURPUR_FRAME = {
    "black": "#0d0814", "rail": ["#8d7fa6", "#7f7198", "#988ab2", "#73668c"], "rail_lit": "#b3a6cc",
    "rail_low": "#544868", "corner": PURPUR_LIT, "corner_lit": "#d6b3da", "corner_low": "#6b4a73", "corner_inner": "#5a3d63",
}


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


# Dark enough for text over the first stratum of the End.
END_SHADE = 0.34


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


def planks(palette=PLANK, gap="#271b13"):
    img = Image.new("RGBA", (64, 32))
    rnd = random.Random(7)
    for row in range(4):
        base = rgb(palette[row])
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
            img.putpixel((x, row * 8 + 7), rgb(gap))
        joint = (row * 23 + 9) % 64
        for y in range(7):
            img.putpixel((joint, row * 8 + y), rgb(gap))
    return img


def frame(look=OAK_FRAME):
    """72px nine-slice, 12px borders: chipped stone rails, wooden corner blocks."""
    img = Image.new("RGBA", (72, 72), (0, 0, 0, 0))
    rnd = random.Random(21)
    black = rgb(look["black"])
    rail = look["rail"]
    for along in range(72):
        for depth in range(12):
            if depth in (0, 11):
                color = black
            elif depth == 1:
                color = rgb(look["rail_lit"])
            elif depth == 10:
                color = rgb(look["rail_low"])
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
                    color = rgb(look["corner_lit"] if x + y < 11 else look["corner_low"])
                elif ring == 3:
                    color = rgb(look["corner_inner"])
                else:
                    color = rgb(rnd.choice(look["corner"]))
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


def end_scene():
    """The End as three parallax layers, 640x200, seamless on x."""
    width, height = 640, 200
    back, middle, front = (Image.new("RGBA", (width, height), (0, 0, 0, 0)) for _ in range(3))
    rnd = random.Random(77)

    def box(layer, x0, y0, x1, y1, colors):
        for y in range(max(0, y0), min(height, y1)):
            for x in range(x0, x1):
                layer.putpixel((x % width, y), rgb(rnd.choice(colors)))

    def island(layer, cx, top, half, colors):
        """Flat above, and narrower with each step below."""
        for step in range(half // 8):
            inset = step * 8 + (0 if step == 0 else rnd.choice((0, 4)))
            box(layer, cx - half + inset, top + step * 6, cx + half - inset, top + step * 6 + 6, colors)

    for cx, top, half in ((70, 74, 40), (250, 52, 24), (400, 88, 48), (560, 60, 32)):
        island(back, cx, top, half, ["#453761", "#3f3259", "#4b3c69"])

    for x, top, w in ((24, 62, 16), (150, 40, 20), (330, 70, 16), (468, 46, 20), (600, 76, 16)):
        box(middle, x, top, x + w, height, ["#2f2446", "#2a203f", "#352950"])
        box(middle, x, top, x + 2, height, ["#46386a"])
        cx = x + w // 2
        box(middle, cx - 3, top - 9, cx + 3, top - 3, ["#f0a8e8", "#d77fd6"])
        box(middle, cx - 1, top - 7, cx + 1, top - 5, ["#ffffff"])
        box(middle, cx - 4, top - 2, cx + 4, top, ["#8f8a94"])

    def height_at(column):
        turn = 2 * math.pi * column * 16 / width
        return int(146 + 8 * math.sin(turn + 1) + 7 * math.sin(3 * turn + 0.2)) // 8 * 8

    tops = [height_at(column) for column in range(width // 16)]

    def chorus(x, y, size):
        """Grows up and to the sides, with a flower at the end of each branch."""
        trunk = size * 8
        box(front, x - 3, y - trunk, x + 3, y, CHORUS)
        if size <= 1:
            box(front, x - 5, y - trunk - 8, x + 5, y - trunk, ["#d9b8de", "#c79fce"])
            box(front, x - 2, y - trunk - 6, x + 2, y - trunk - 2, ["#f4e6f5"])
            return
        for side in rnd.choice(((-1, 1), (-1, 1), (1,), (-1,))):
            reach = rnd.choice((8, 12))
            box(front, min(x, x + side * reach) - 3, y - trunk, max(x, x + side * reach) + 3, y - trunk + 6, CHORUS)
            chorus(x + side * reach, y - trunk + 2, size - rnd.choice((1, 2)))

    for column, size in ((2, 4), (7, 3), (12, 2), (25, 4), (30, 3), (35, 5), (38, 2)):
        chorus(column * 16 + 8, tops[column], size)

    ground = field(END_STONE, 700, 1.0)
    for column, top in enumerate(tops):
        for x in range(column * 16, column * 16 + 16):
            for y in range(top, height):
                level = max(0, (y - 160) // 8)
                shade = max(END_SHADE, (1.06 if y < top + 2 else 0.92) - 0.14 * level)
                front.putpixel((x, y), tuple(min(255, int(c * shade)) for c in ground.getpixel((x % 64, y % 64))[:3]) + (255,))
    return back, middle, front


def stars():
    img = Image.new("RGBA", (256, 96), (0, 0, 0, 0))
    rnd = random.Random(5)
    for _ in range(70):
        color = rgb(rnd.choice(("#ffffff", "#c9b8e6", "#8d7fa6", "#6a5a86")))
        img.putpixel((rnd.randrange(256), rnd.randrange(96)), color)
    return img


CART = """
..0000................0000..
.01111................11110.
0544444444444444444444444430
0333333333333333333333333320
0111111111111111111111111110
.03333333133333333133333320.
.03422242134222242134222410.
.03222222132222222132222210.
.03222000132222222100022210.
.02220332022222222033202110.
.01103111201111110311120110.
..000314210000000031421000..
....0212110......0212110....
.....02110........02110.....
......000..........000......"""


def stamp(image, art, left, top):
    """Paint a drawing made of the letters of KEY."""
    for y, line in enumerate(art.strip("\n").split("\n")):
        for x, char in enumerate(line):
            if char != ".":
                image.putpixel((left + x, top + y), rgb(KEY[char]))


def cart():
    """Minecart carrying the chest of the icons."""
    img = Image.new("RGBA", (28, 24), (0, 0, 0, 0))
    chest = ICONS["chest"].strip("\n").split("\n")[1:]
    stamp(img, "\n".join(chest), 6, 0)
    stamp(img, CART, 0, 9)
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


def clouds(lit="#ffffff", shadow="#d3dfee"):
    img = Image.new("RGBA", (512, 96), (0, 0, 0, 0))
    rnd = random.Random(12)
    for cx, cy, w in ((20, 12, 88), (170, 40, 64), (290, 8, 104), (430, 48, 56)):
        for bx in range(0, w, 8):
            top = cy + rnd.choice((0, 0, 8))
            for y in range(top, cy + 16):
                for x in range(cx + bx, cx + bx + 8):
                    color = lit if y < cy + 11 else shadow
                    img.putpixel((x % 512, y), rgb(color)[:3] + (225,))
    return img


ICONS = {
    "book": """
................
...kkkkkkkkkkk..
..kmnnnnnnnnnmk.
..klonnnnnnnnmk.
..uxwnnnxxnnnmk.
..klnnnxyxwnnmk.
..klnnxywwxwnmk.
..klnnxxwwwvnmk.
..klnnnxwwvnnmk.
..uxwnnnwvnnnmk.
..klnnnnnnnnmmk.
..klmmmmmmmmmlk.
..kUXXXXXXXXXWk.
..kUWXWWXWWXWVk.
..klmmmmmmmmmlk.
...kkkkkkkkkkk..""",
    "terminal": """
.00000000000000.
0544444444444430
0400000000000020
04YYYYYYYYYYYZ20
04YpYYYYYYYYZZ20
04YzpYYYYYYYYZ20
04YYzpYYYYYYYY20
04YzpYYYYYYYYY20
04YpYYzzzpYYYY20
04YYYYYYYYYYYY20
0433333333333n20
0222222222222210
.00000133200000.
....01333210....
...0144333210...
...0000000000...""",
    "chest": """
................
..aaaaaaaaaaaa..
.abeeffeeeeeeba.
.beffeeeeeeeedb.
abeeeeeeeeeeedba
abbbbbbbbbbbbbba
abdeee0440eeedba
abdddd4543ddddba
abcccc4332ccccba
aaaaaa3221aaaaaa
abdddd0220ddddba
abdeeed00deeedba
abddddddddddccba
abccccccccccccba
aabbbbbbbbbbbbaa
.aaaaaaaaaaaaaa.""",
    "shield": """
..0000000000000.
.055444444444430
.04jjjjjhhhhh320
.04jiiiixhhhh320
.04jiiiixhhhh320
.04jiiiixhhhh320
.04jxxxxywwww320
.04jiiiixhhhh320
.04jiiiixhhhh320
.04iiiiixhhhg320
..04iiiixhhg320.
..04iiiixhhg320.
...04iiiwhg320..
....04iiwg320...
.....0322210....
......00000.....""",
    "table": """
................
..aaaaaaaaaaaa..
.aeefaeffaeeda..
.abbbbbbbbbbbba.
aeeffaeffeaeedda
abbbbbbbbbbbbbba
afffeaffffaeeeda
adddddddddddddda
abbbbbbbbbbbbbba
aeb4443bb4bb3bda
adb3332bb43b3bca
adbbebbbbb34bbca
adbbebbbbnbbnbca
adbbebbbbnbbnbca
acccccccccccccba
aaaaaaaaaaaaaaaa""",
    "sign": """
aaaaaaaaaaaaaaaa
afffeffffffeffea
aedeeaaaaaeedeca
aeeeaaeedaaeeeca
adeeeeeeeaaeedca
abccccccaacccbca
afeffefaaeffefca
aeedeeeeeeedeeca
adeeeeeaaeeeedca
accdccddccdcccba
aaaaaaaaaaaaaaaa
......adcba.....
......adcba.....
......adcba.....
......adcba.....
......aaaaa.....""",
    "pickaxe": """
................
....AAAAAAA.....
...AEEDDDDCAA...
...ABBCCDDDCaba.
....AAABBCDaeca.
.......AABaecaA.
........aecaDDA.
.......aecaACDA.
......aecaA.BCA.
.....aeca...ACDA
....aeca....ABCA
...aeca......BCA
..aeca.......ABA
.aeca.........A.
.acb............
..a.............""",
    "rocket": """
.......kk.......
......konk......
.....konnmk.....
.....knnmmk.....
....konnmmlk....
....kkkkkkkk....
....UXXXnnmU....
....UXXnnmVU....
....UXnnWVmU....
....UnnXWmmU....
....UmXXmmVU....
....UUUUUUUU....
.....yadcay.....
....wxadcaxw....
.....wadcaw.....
......aaaa......""",
    "bundle": """
.....gg..AA.....
....gJjgAEDA....
...gJjjiADDCA...
...gjjikkDCCA...
..aakiknokCBaa..
.affaknnmmkafea.
.aeeffffeeeeeda.
..aaccccccccaa..
...uxyxxxxwwu...
..aedddddddcca..
.aefeddddddddca.
aefeddddddddddca
aeeddddddddddcba
aedddddddddddcba
.accddddddddcba.
..aaaaaaaaaaaa..""",
    "lever": """
.............aa.
............afea
...........afeca
..........aedca.
.........aedca..
........aedca...
.......aedca....
......aedca.....
..00kkaedcak00..
.0554kmdcml4430.
05444kllllk43320
0434444444433210
0333343333332110
0122212222111110
0111111121111110
.00000000000000.""",
    "spyglass": """
..........LL....
.........L5SLL..
........LyT5TSL.
........Lx5TSSRL
.......LOOQTSRRL
......LOONNQSRQL
.....LOONNNNvvL.
....LyONNNNMLL..
....LyxNNNML....
....LOxwNML.....
...LONNwvL......
..LONNMLL.......
.LONNML.........
LyxNML..........
LxwvL...........
.LvL............""",
    "barrier": """
....kkkkkkkk....
..kkonnnnnnlkk..
.konnnmmmmnnmlk.
.knnmkkkkkknnmk.
konmk....konnmlk
knnk....konmlnmk
knmk...konmkknmk
knmk..konmk.kmmk
knmk.konmk..kmmk
knmkkonmk...kmlk
knmnonmk....kmlk
klnnnmk....kmmlk
.knmmmkkkkkmmlk.
.klmmmmmmmmmllk.
..kklllllllkkk..
....kkkkkkkk....""",
    "command": """
......MMMM......
....MMMOOMMM....
..MMMOOPPOOMMM..
MMMOOPPMMPPOOMMM
MOOPPMMOOMMPPOOM
OPOOOPPMMPPOOOOM
NOPPOOOPPOOOOONL
NLOOPPOPPOOONNLL
NLLLOOPPOONNLLLL
NLzLLLOONNLL33LL
NLLzLLLONL33LLLL
NLzLLLLONLLLxxLL
LMLLzzLONLxxLLLL
..MMLLLONLLLLL..
....MMLONLLL....
......MMLL......""",
    "grass": """
......hiih......
....hijjijih....
..hijJjjjijjih..
hjjjijjJjjijjjih
hijjJjjjjjjJjijh
ijjjjjijjjJjjjhh
iijiJjjjJjijihhg
hthijjJjjJhhghgh
tsihiiijhihhrhrg
qtthtihihgsggsrq
qssssthighsrsssq
qstststhsrrrrrrq
qrstrsstrsrsrsqq
..rrtstssrsrqq..
....rrssrrqq....
......rrqq......""",
    "snow": """
......RSSR......
....RSTTTTSR....
..RST5T5TTTTSR..
RT5T555TT5TT5TSR
RSTT5T5T5T555TTR
TT5T555T5T5T5TSR
ST5TT5T5555TTSSR
RSTTT55555SSSRsR
tsTsTSTTSTRSrRrs
qttsTtTTRSRSRsrq
qsssSsSSRssrsssq
qstststtsrrrrrrq
qrstrsstrsrsrsqq
..rrtstssrsrqq..
....rrssrrqq....
......rrqq......""",
    "ender": """
................
..FFFFFFFFFFFF..
.FGIIKKIIIIIIGF.
.GIKIIIIIIIIIHG.
FGIIIIIIIIIIIHGF
FGGGGGGGGGGGGGGF
FGIIIIACCAIIIHGF
FGICIACDDCAICHGF
FGHHHCDE0DCHHHGF
FFFFFCDD0DCFFFFF
FGHHHACDDCAHHHGF
FGICIIACCAIICHGF
FGIIHHHHHHHHHHGF
FGHHHHHHHHHHHHGF
FFGGGGGGGGGGGGFF
.FFFFFFFFFFFFFF.""",
    "chain": """
..00000.........
.0544430........
054000230.......
0430.00430......
0420...0420.....
04200.054330....
.0333004430210..
..0222330.0430..
...00144330420..
.....0210042300.
......04300.0320
.......0430..420
........04300420
.........0333210
..........02210.
...........000..""",
    "nametag": """
..........00....
.........0440...
........04..40..
.......U0...04..
......UXU..0440.
.....UXXWUU400..
....UXXWXX0VU...
...UXbXWXXWVU...
..UXXWbXWXWVU...
.UXXbXWbXWVU....
UXXWXbXWXVU.....
UWXXWXbXVU......
.UWXXWXVU.......
..UWXXVU........
...UWVU.........
....UU..........""",
    "clock": """
.....uuuuuu.....
...uuyyyxxxuu...
..uyyxxxxxxwwu..
.uyxxuuuuuuwwvu.
.uyxuTTT0TSSwvu.
uyxuTTTT0TyxSwvu
uyxuTTTT0TxwSwvu
uxxuTTTT0SSSSwvu
uxxuT0000SSSRwvu
uxwuSSSSSSRRRwvu
uxwuIIIIIIHHHvvu
.uxwIIKHHHHHvvu.
.uwwwHHHKHGvvvu.
..uwwwwwvvvvvu..
...uuwwvvvvuu...
.....uuuuuu.....""",
    "totem": """
.....uuuuuu.....
....uyyxxxwu....
...uyyxxxxxwu...
...uxvvxxvvwu...
...uxgjwxgjwu...
...uxghxxghvu...
...uwxuxxuwvu...
.uuuuwwuuwvuuuu.
uyxxxuuwwuuxxxwu
uxxwwyxxxxwxwwvu
uwvuuxxDCwwuuvvu
.uu.uxwCBwvu.uu.
....uxxwwwvu....
.....uxwwvu.....
......uwvu......
.......uu.......""",
    "quill": """
.............00.
............0550
UUUUUUUUUU.0554.
UXXXXXXXXX05540.
UXbbbbXXX055440.
UXXXXXXX0555430.
UXbbbXX05545430.
UXXXXXX0554430U.
UXbbXX0554430VU.
UXXXXX054430WVU.
UXbbb044300XWVU.
UXXXX0300XXXWVU.
UXbb00bbbbXWWVU.
UXXX0XXXXXWWVVU.
UWWWWWWWWWVVVVU.
.UUUUUUUUUUUUU..""",
    "yes": """
................
................
.............gg.
............gJjg
...........gJjig
..........gJjig.
.gg......gJjig..
gJjg....gJjig...
gjjig..gJjig....
.gjjiggJjig.....
..gjjijjig......
...gjjjig.......
....gjig........
.....gg.........
................
................""",
    "part": """
................
................
................
................
................
...uuu..........
..uyxxu.....uu..
.uyxxxxu...uxwu.
.uxwuuxxu.uxxwu.
.uwu..uxxuxxwu..
..u....uxxxwu...
........uwwu....
.........uu.....
................
................
................""",
    "no": """
................
................
..kk........kk..
.knnk......knnk.
.kmnnk....knnmk.
..kmnnk..knnmk..
...kmnnkknnmk...
....kmnnnnmk....
.....kmnnmk.....
....knnmmnnk....
...knnmkkmnnk...
..knnmk..kmnnk..
.knnmk....kmnnk.
.kmmk......kmmk.
..kk........kk..
................""",
    "heart": """
................
................
..kkkk....kkkk..
.knnnnk..knnnnk.
knoonnnkknnnnmmk
knoonnnnnnnnnmmk
knnnnnnnnnnnnmmk
knnnnnnnnnnnmmmk
.knnnnnnnnnnmmk.
..knnnnnnnnmmk..
...knnnnnnmmk...
....knnnnmmk....
.....knnmmk.....
......kmmk......
.......kk.......
................""",
    "heartless": """
................
................
..1111....1111..
.100001..100001.
1000000110000001
1000000000000001
1000000000000001
1000000000000001
.10000000000001.
..100000000001..
...1000000001...
....10000001....
.....100001.....
......1001......
.......11.......
................""",
    "penguin": """
................
.....000000.....
....01110000....
....01100000....
....05500550....
....05000050....
....00wxxw00....
....00vwwv00....
...0045555400...
..010555555010..
.01005555550010.
.00005555550000.
.0.0055555500.0.
..uuu044440uuu..
.uxxwu0000uwxxu.
.uuuuu....uuuuu.""",
    "apple": """
................
.........a..gg..
........ab.gJjg.
........abgJjig.
...kkkk.abkgggk.
..knnnnkbknnnmmk
.knoonnnnnnnnmmk
.knoonnnnnnnnmmk
.knonnnnnnnnnmmk
.knnnnnnnnnnnmmk
.knnnnnnnnnnmmmk
.kmnnnnnnnnnmmlk
..kmnnnnnnnmmlk.
..kmmnnnnnmmmlk.
...kllmkkkmllk..
....kkk...kkk...""",
    "window": """
.aaaaaaaaaaaaaa.
aeeeeeeeeeeeeeca
aeaaaaaaaaaaaaca
aeaTTSRdcTTSRaca
aeaTSRRdcTSRRaca
aeaSRRTdcSRRTaca
aeaRRTSdcRRTSaca
aeaddddddddddaca
aeaccccdcccccaca
aeaTTSRdcTTSRaca
aeaTSRRdcTSRRaca
aeaSRRTdcSRRTaca
aeaRRTSdcRRTSaca
aeaaaaaaaaaaaaca
accccccccccccbba
.aaaaaaaaaaaaaa.""",
    "clapper": """
................
0000000000000000
0155511155511150
0555111555111550
0551115551115550
0000000000000000
0222222222222220
021111yw11111100
021111yxw1111100
021111yxxxw11100
021111yxxxxw1100
021111yxxxw11100
021111yxw1111100
021111yw11111100
0200000000000000
0000000000000000""",
}
# Each line is a material, from its outline to its highlight.
KEY = {
    "a": "#2b1a10", "b": "#593819", "c": "#80552d", "d": "#a97840", "e": "#cb9a5c", "f": "#e8c389",  # wood
    "0": "#1d1f27", "1": "#454854", "2": "#737783", "3": "#a7abb3", "4": "#d7dadc", "5": "#ffffff",  # iron
    "u": "#4f2c0b", "v": "#a0621a", "w": "#dc9a2c", "x": "#f7cd4f", "y": "#fff3ae",  # gold
    "k": "#3b0d14", "l": "#7d1d24", "m": "#b7352f", "n": "#e05f45", "o": "#f79c7b",  # red
    "g": "#1b3513", "h": "#3b6a2b", "i": "#5c9a3c", "j": "#86c552", "J": "#bde67c",  # green
    "q": "#2e1c14", "r": "#5a3b29", "s": "#7f573b", "t": "#a07554",  # dirt
    "A": "#0c3542", "B": "#1c7480", "C": "#33b8b1", "D": "#74e8d8", "E": "#d9fff6",  # diamond
    "F": "#0e0b1a", "G": "#241d3c", "H": "#3b315e", "I": "#5d5089", "K": "#8b7dbb",  # obsidian
    "L": "#43200e", "M": "#8d4823", "N": "#c26c3b", "O": "#e2965c", "P": "#f7c391",  # copper
    "Q": "#3f5c7c", "R": "#7fa3c4", "S": "#b4d0e6", "T": "#e1eff8",  # snow
    "U": "#5b4a33", "V": "#b9a27a", "W": "#ddcba4", "X": "#f6ecd2",  # paper
    "Y": "#0b1410", "Z": "#18281e", "p": "#6fd15f", "z": "#c9ffb5",  # screen
}


def icons():
    sheet = Image.new("RGBA", (16 * len(ICONS), 16), (0, 0, 0, 0))
    for index, art in enumerate(ICONS.values()):
        stamp(sheet, art, index * 16, 0)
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


INK = re.compile(r"""'(\w)': *rgb\((?:"#|0x)([0-9A-Fa-f]{6})""")


def after(path, name):
    """The part of a file of the program that starts at a name."""
    source = (PROGRAM / path).read_text(encoding="utf-8")
    return source[source.index(name):]


def rows_after(path, name):
    return re.findall(r'"([.a-z]{8})"', after(path, name))[:8]


def inks_after(path, name):
    """The colors up to the end of the first list of them."""
    source = after(path, name)
    source = source[INK.search(source).start():]
    return {letter: rgb("#" + color) for letter, color in INK.findall(source[:source.index("}")])}


def app_icons():
    """The icons of the program: its sections, the kinds of addons, and the blocks of the instances."""
    drawn = [(rows_after("hotbar.go", f"func {name}()"), inks_after("hotbar.go", f"func {name}()")) for name in ("house", "gear", "book")]
    for kind in ("Modpack", "Mod", "ResourcePack", "Shader"):
        drawn.append((rows_after("picture/art.go", f"addon.{kind}: {{ //"), inks_after("picture/art.go", f"addon.{kind}: ".ljust(20) + "{'a'")))
    block = rows_after("picture/art.go", "var blockArt")
    colors = after("picture/art.go", "var blockColors").split("\n}")[0]
    for line in colors.split("\n")[1:]:
        drawn.append((block, {letter: rgb("#" + color) for letter, color in INK.findall(line)}))
    sheet = Image.new("RGBA", (8 * len(drawn), 8), (0, 0, 0, 0))
    for index, (rows, inks) in enumerate(drawn):
        for y, row in enumerate(rows):
            for x, letter in enumerate(row):
                if letter in inks:
                    sheet.putpixel((8 * index + x, y), inks[letter])
    return sheet


def app_sign():
    """The logo that the program draws in the terminal. The eyes have half of a pixel."""
    rows = after("signs.go", "largeLetters = `").split("`")[1].strip().split("\n")
    inks = {letter: rgb("#" + color) for letter, color in INK.findall(after("sign.go", "var signInks"))}
    img = Image.new("RGBA", (2 * len(rows[0]), 2 * len(rows)), (0, 0, 0, 0))
    for y, row in enumerate(rows):
        for x, letter in enumerate(row):
            if letter in inks:
                img.paste(inks[letter], (2 * x, 2 * y, 2 * x + 2, 2 * y + 2))
    column, line = 4, 5
    for x, quarters in enumerate(("1111", "1101", "", "1110", "1111")):
        for quarter, light in enumerate(quarters):
            left, top = 2 * (column + x) + quarter % 2, 4 * line + 2 * (quarter // 2)
            img.paste(inks["W" if light == "1" else "K"], (left, top, left + 1, top + 2))
    return img


def save(image, name):
    path = OUT / name
    path.parent.mkdir(exist_ok=True)
    image.save(path, optimize=True)
    print(f"{name}: {image.width}x{image.height}, {path.stat().st_size} bytes")


def save_end():
    ground = field(END_STONE, 700, END_SHADE)
    purpur = field(PURPUR, 800, 0.4, blocks=8, run=5)
    obsidian = field(OBSIDIAN, 900, 0.55, blocks=8, run=6, ores=((6, 2, "#b45cff"), (1, 5, "#b45cff")))
    save(ground, "end/tile-dirt.png")
    save(purpur, "end/tile-stone.png")
    save(obsidian, "end/tile-deepslate.png")
    save(edge(ground, 1), "end/edge-dirt.png")
    save(edge(purpur, 2), "end/edge-stone.png")
    save(planks(END_PLANK, "#140f1d"), "end/tile-planks.png")
    save(frame(PURPUR_FRAME), "end/frame.png")
    for layer, name in zip(end_scene(), ("back", "middle", "front")):
        save(layer, f"end/scene-{name}.png")
    save(clouds("#4b3a63", "#3a2c50"), "end/clouds.png")
    save(stars(), "end/stars.png")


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
    save(app_icons(), "app-icons.png")
    save(app_sign(), "app-sign.png")
    save_end()


if __name__ == "__main__":
    main()
