# /// script
# requires-python = ">=3.11"
# dependencies = ["pillow"]
# ///
"""Compose the README image from three iPhone Simulator screenshots.

Usage: uv run docs/images/compose.py list.png event.png band.png

The screenshots are full-screen captures from an iPhone 18 Pro (1206x2622) with
the app open in Safari. The status bar and the Safari toolbar are cropped off,
and the screens are cascaded to the south-east, the last one on top. Writes
journey.png next to this script.
"""

import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

DEVICE = (1206, 2622)
CROP = (0, 186, 1206, 2326)  # between the status bar and the Safari toolbar
WIDTH = 804  # width of one screen in the composition
DX, DY = 450, 380  # offset of each screen from the one below it
MARGIN = 60
RADIUS = 48
SCALE = 4  # supersampling for smooth corners


def load(path):
    shot = Image.open(path).convert("RGBA")
    if shot.size != DEVICE:
        sys.exit(f"{path}: expected {DEVICE}, got {shot.size}; adjust DEVICE and CROP")
    shot = shot.crop(CROP)
    return shot.resize((WIDTH, round(shot.height * WIDTH / shot.width)), Image.LANCZOS)


def rounded(size, mode, background, **style):
    """A rounded rectangle filling size, drawn large and scaled down."""
    big = Image.new(mode, (size[0] * SCALE, size[1] * SCALE), background)
    box = (0, 0, big.width - 1, big.height - 1)
    ImageDraw.Draw(big).rounded_rectangle(box, RADIUS * SCALE, **style)
    return big.resize(size, Image.LANCZOS)


def main():
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    shots = [load(path) for path in sys.argv[1:]]
    size = shots[0].size
    canvas = Image.new(
        "RGBA", (size[0] + 2 * DX + 2 * MARGIN, size[1] + 2 * DY + 2 * MARGIN)
    )
    mask = rounded(size, "L", 0, fill=255)
    border = rounded(
        size, "RGBA", (0, 0, 0, 0), outline=(110, 90, 150, 255), width=3 * SCALE
    )
    for i, shot in enumerate(shots):
        x, y = MARGIN + i * DX, MARGIN + i * DY
        shadow = Image.new("RGBA", canvas.size)
        shadow.paste((0, 0, 0, 140), (x, y + 10), mask)
        canvas.alpha_composite(shadow.filter(ImageFilter.GaussianBlur(22)))
        shot.putalpha(mask)
        shot.alpha_composite(border)
        canvas.alpha_composite(shot, (x, y))
    out = Path(__file__).with_name("journey.png")
    canvas.save(out, optimize=True)
    print(f"{out}: {canvas.width}x{canvas.height}")


if __name__ == "__main__":
    main()
