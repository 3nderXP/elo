#!/usr/bin/env python3
"""Generate the special frames of the wall of contributors.

Each one is drawn from code around a portrait of 40x40, in the middle of a canvas of 80x80.
What goes over the edge of the frame, such as a crown, stays inside that canvas.

    python3 scripts/gen-portrait-frames.py
"""
import math
import pathlib
import random

from PIL import Image

OUT = pathlib.Path(__file__).resolve().parents[1] / "site" / "assets" / "img" / "portraits"

CANVAS = 80
RAIL_START, RAIL_END = 12, 67
RAIL_DEPTH = 8

GOLD = {
    "k": "#120c08", "w": "#fff3b8", "l": "#ffdf70", "y": "#f0b02e", "o": "#b8741c",
    "c": "#5fe8e0", "C": "#d5fffb", "d": "#1f9aa0", "r": "#e0383e", "R": "#ff9a8c",
    "e": "#2fc462", "E": "#b4ffc4", "g": "#14783c",
}
NETHERITE = ["#4a4247", "#40393e", "#544b50", "#373135"]

# The same letters as in GOLD, so every place uses the same drawings.
SILVER = {
    "k": "#0c0e12", "w": "#ffffff", "l": "#e3e8ee", "y": "#aeb7c2", "o": "#66707e",
    "c": "#b78bff", "C": "#efe4ff", "d": "#6b3fc0",
    "e": "#3f7de0", "E": "#b9d6ff", "g": "#1d418f",
}
DEEPSLATE = ["#3a4150", "#333a48", "#444c5c", "#2e3441"]
COPPER = {
    "k": "#140b07", "w": "#ffd9b8", "l": "#f0a070", "y": "#c26c3b", "o": "#7d3d1c",
    "c": "#56b897", "C": "#c8f2df", "d": "#2c7560",
}
SPRUCE = ["#4a3020", "#402819", "#553826", "#372215"]

# Half of each drawing: the other half is its reflection.
CROWN = """
...........k
..........kC
.kk......kCc
krrk.....kcc
kRrk..k...kd
.kyk.kCk..ky
.kywkkck.kyl
.klywykyykyl
.klyywyyywyl
.koyyyyyyyyy
.kokrkokckor
.kokrkokckoR
.kooyyyyyyyy
.kkkkkkkkkkk
"""
WING = """
kkkkk.........
kwllyykk......
.kkoyylyykk...
...kkoyylyykkk
kkkkkkoyyylyyk
kwllyyyyoyyylk
.kkoyylyyyoyyk
...kkoyyylyyyk
..kkkkkoyyylyk
..kwllyyyoyyyk
...kkoyylyyoyk
.....kkoyyylyk
....kkkkkoyyyk
....kwllyyyoyk
.....kkoyylyyk
.......kkkoyyk
..........kkkk
"""
TIARA = """
.........k
........kC
.......kCc
..kk...kcc
.kCck...kd
.kcdkk.kyw
..kylykyly
..klyyyyly
..koyyyyyy
..kkkkkkkk
"""
SHORT_WING = """
........kkkkkk
..kkkkkoyyylyk
..kwllyyyoyyyk
...kkoyylyyoyk
.....kkoyyylyk
....kkkkkoyyyk
....kwllyyyoyk
.....kkoyylyyk
.......kkkoyyk
..........kkkk
"""
STUD = """
....kk
...kll
..klCC
.klCcc
.klccc
.koccd
..kodd
...koo
....kk
"""
EMBLEM = """
....kkkkkkkk
..kkyyllllll
.kywlokkkkkk
kywlokEEeeee
kyyokEEeeeee
.kyyokEeeeee
..kyyokeeeeg
...kyyokeegg
....kyyokegg
.....kyyokgg
......kyyokk
.......kkyyy
.........kkk
"""
SPARKLE = """
...m...
...m...
..mpm..
mmpwpmm
..mpm..
...m...
...m...
"""

# From the top to the bottom, as in the sun of the portfolio of its owner.
SUNSET = ["#ff4dff", "#f000ff", "#c200ff", "#9800ff", "#7c00ff", "#6859fe", "#45b0ff", "#2de2e6"]
NIGHT, DUSK, HORIZON = "#0b0220", "#150634", "#2b0a57"
PINK, CYAN = "#ff3cac", "#2de2e6"
SPARKLES = {"m": "#f000ff", "p": "#ff7ad1", "w": "#ffffff"}


def rgb(value, alpha=255):
    return tuple(int(value[i:i + 2], 16) for i in (1, 3, 5)) + (alpha,)


def blank():
    return Image.new("RGBA", (CANVAS, CANVAS), (0, 0, 0, 0))


def stamp(image, art, colors, left, top):
    for y, line in enumerate(art.strip("\n").split("\n")):
        for x, letter in enumerate(line):
            if letter != ".":
                image.putpixel((left + x, top + y), rgb(colors[letter]))


def lines_of(art):
    return art.strip("\n").split("\n")


def reflected(art):
    return "\n".join(line + line[::-1] for line in lines_of(art))


def wings(image, art, metal, top):
    stamp(image, art, metal, 0, top)
    stamp(image, "\n".join(line[::-1] for line in lines_of(art)), metal, CANVAS - 14, top)


def rails():
    """Every pixel of the frame, with how deep it is, from 0 on the outside."""
    for y in range(RAIL_START, RAIL_END + 1):
        for x in range(RAIL_START, RAIL_END + 1):
            depth = min(x - RAIL_START, y - RAIL_START, RAIL_END - x, RAIL_END - y)
            if depth < RAIL_DEPTH:
                yield x, y, depth


def is_lit(x, y):
    """The light comes from the top left."""
    return x + y < CANVAS


def corner(image, metal, left, top):
    """A block of metal with a gem inside."""
    side = 16
    for y in range(side):
        for x in range(side):
            ring = min(x, y, side - 1 - x, side - 1 - y)
            is_cut = min(x, side - 1 - x) + min(y, side - 1 - y) < 2
            diamond = abs(x - 7.5) + abs(y - 7.5)
            if is_cut:
                continue
            if ring == 0 or 5 <= diamond < 6 and ring > 2:
                color = "k"
            elif diamond < 5:
                color = "C" if x + y < 11 else "c" if x + y < 18 else "d"
            elif ring == 1:
                color = "w" if x + y < side - 1 else "o"
            else:
                color = "l" if x + y < side - 1 else "y"
            image.putpixel((left + x, top + y), rgb(metal[color]))


def bars(metal, stone):
    """Stone between two lines of metal."""
    image = blank()
    chance = random.Random(8)
    for x, y, depth in rails():
        lines = {0: "k", 1: "l" if is_lit(x, y) else "o", 5: "k", 6: "o" if is_lit(x, y) else "l", 7: "k"}
        image.putpixel((x, y), rgb(metal[lines[depth]] if depth in lines else chance.choice(stone)))
    return image


def corners(image, metal):
    for left in (8, 56):
        for top in (8, 56):
            corner(image, metal, left, top)


def first():
    """Gold and netherite, with a crown, wings, an emerald, and diamonds."""
    image = bars(GOLD, NETHERITE)
    wings(image, WING, GOLD, 31)
    corners(image, GOLD)
    stamp(image, reflected(CROWN), GOLD, 28, 1)
    stamp(image, reflected(EMBLEM), GOLD, 28, 63)
    return image


def second():
    """Silver and deepslate, with a tiara, shorter wings, a sapphire, and amethysts."""
    image = bars(SILVER, DEEPSLATE)
    wings(image, SHORT_WING, SILVER, 35)
    corners(image, SILVER)
    stamp(image, reflected(TIARA), SILVER, 30, 5)
    stamp(image, reflected(EMBLEM), SILVER, 28, 63)
    return image


def third():
    """Copper and wood, only with gems, of the green that copper gets with time."""
    image = bars(COPPER, SPRUCE)
    corners(image, COPPER)
    stamp(image, reflected(STUD), COPPER, 34, 9)
    stamp(image, reflected(STUD), COPPER, 34, 62)
    return image


def sunset(y, first, last):
    position = (y - first) / (last - first)
    return SUNSET[min(len(SUNSET) - 1, int(position * len(SUNSET)))]


# The stage of who made Elo, in pixels of the art. The page shows each one as 3, and draws the lines that
# come closer over the floor, because they move.
STAGE = (288, 132)
MIDDLE, LINE, VANISHING = 144, 92, 84
SUN = (143.5, 54, 50)
SUN_GAPS = {53, 58, 59, 64, 65, 70, 71, 72, 77, 78, 79, 84, 85, 86, 87}
SKY = (NIGHT, "#12042b", DUSK, "#1f0745", HORIZON, "#43106b", "#6a1780")


def sky(image):
    """Bands of color, and a row of squares where one changes into the next."""
    for y in range(LINE):
        position = y / LINE * len(SKY)
        for x in range(image.width):
            band = int(position + (0.12 if (x + y) % 2 else -0.12))
            image.putpixel((x, y), rgb(SKY[max(0, min(len(SKY) - 1, band))]))


def stars(image):
    chance = random.Random(4)
    for _ in range(90):
        image.putpixel((chance.randrange(image.width), chance.randrange(LINE - 24)), rgb(chance.choice(("#ffffff", "#8d7fc6", "#5a4a94"))))
    for left, top in ((62, 14), (84, 34), (214, 18), (196, 6), (34, 40), (246, 46)):
        stamp(image, SPARKLE, SPARKLES, left, top)


def sun(image):
    """It goes down behind the horizon, cut by lines that grow to the bottom."""
    across, down, radius = SUN
    for y in range(LINE):
        for x in range(image.width):
            if y not in SUN_GAPS and math.dist((x, y), (across, down)) <= radius:
                image.putpixel((x, y), rgb(sunset(y, down - radius, LINE)))


def floor(image):
    """Only the lanes that go to the horizon."""
    for y in range(LINE, image.height):
        depth = y - LINE
        for x in range(image.width):
            image.putpixel((x, y), rgb(PINK if depth == 0 else HORIZON if depth < 5 else DUSK if depth < 18 else NIGHT))
        color = rgb("#7a1c78" if depth < 5 else "#b42a94" if depth < 14 else PINK)
        for lane in range(20):
            far, near = (int((lane + 0.5) * (row - VANISHING)) for row in (y, y + 1))
            for away in range(far, max(far + 1, near)):
                if depth and away < MIDDLE:
                    image.putpixel((MIDDLE + away, y), color)
                    image.putpixel((MIDDLE - 1 - away, y), color)


def stage():
    image = Image.new("RGBA", STAGE)
    sky(image)
    stars(image)
    sun(image)
    floor(image)
    return image


def is_chamfered(x, y):
    return min(x - RAIL_START, RAIL_END - x) + min(y - RAIL_START, RAIL_END - y) < 4


def tube(image):
    """A line of neon outside, another inside, and the night between them."""
    for x, y, depth in rails():
        if is_chamfered(x, y):
            continue
        across = min(x - RAIL_START, RAIL_END - x) + min(y - RAIL_START, RAIL_END - y)
        depth = min(depth, across - 4)
        neon = sunset(y, RAIL_START, RAIL_END + 1)
        colors = {0: NIGHT, 1: neon, 2: neon, 6: CYAN if is_lit(x, y) else PINK, 7: NIGHT}
        between = HORIZON if (x + y) % 6 == 0 else DUSK
        image.putpixel((x, y), rgb(colors.get(depth, between)))


def brackets(image):
    for along in range(9):
        for thick in range(2):
            for x, y in ((9 + along, 9 + thick), (9 + thick, 9 + along)):
                for column, color in ((x, CYAN), (CANVAS - 1 - x, PINK)):
                    image.putpixel((column, y), rgb(color))


def synthwave():
    """Only neon: the sun and the floor are on the stage behind it."""
    image = blank()
    tube(image)
    brackets(image)
    return image


def glow(image):
    """The light around the neon. The page makes it stronger and weaker."""
    light = blank()
    drawn = {(x, y) for x in range(CANVAS) for y in range(60) if image.getpixel((x, y))[3]}
    for y in range(66):
        for x in range(CANVAS):
            if (x, y) in drawn or RAIL_START < x < RAIL_END and RAIL_START < y:
                continue
            away = min(math.dist((x, y), near) for near in drawn)
            if away < 4:
                light.putpixel((x, y), rgb(sunset(y, 0, 66), int(150 - 36 * away)))
    return light


def save(image, name):
    OUT.mkdir(parents=True, exist_ok=True)
    path = OUT / name
    image.save(path, optimize=True)
    print(f"{name}: {image.width}x{image.height}, {path.stat().st_size} bytes")


def main():
    neon = synthwave()
    for place, frame in enumerate((first(), second(), third()), start=1):
        save(frame, f"place-{place}.png")
    save(neon, "synthwave.png")
    save(glow(neon), "synthwave-glow.png")
    save(stage().quantize(64), "synthwave-stage.png")


if __name__ == "__main__":
    main()
