"""Crop a local picture to the official A2687 custom-cover JPEG.

The app ships a `375x375` crop overlay (`crop_cover_375x375.png`) and names
uploads `*.cropped_image.jpg`, but every official file fetched from this
account is **240×240**. Cloud `hash_code` is IEEE CRC-32 of those JPEG bytes
(`0x` + 8 hex digits) — matched on all five pictures.
"""

from __future__ import annotations

import io
import zlib
from pathlib import Path
from typing import Union

from .cloud import format_hash_code

PathLike = Union[str, Path]

SCREEN_SIZE = 240
JPEG_QUALITY = 85
MIN_QUALITY = 15
MAX_BYTES = 20 * 1024


def jpeg_hash_code(data: bytes) -> int:
    """IEEE CRC-32 of the JPEG file bytes, matching cloud `hash_code`."""
    return zlib.crc32(data) & 0xFFFFFFFF


def hash_hex(data: bytes) -> str:
    return format_hash_code(jpeg_hash_code(data))


def _encode_jpeg(image, quality: int) -> bytes:
    buf = io.BytesIO()
    image.save(buf, format="JPEG", quality=quality, optimize=True, subsampling=2)
    return buf.getvalue()


def encode_screensaver_jpeg(
    source: PathLike | bytes,
    *,
    size: int = SCREEN_SIZE,
    quality: int = JPEG_QUALITY,
    max_bytes: int | None = MAX_BYTES,
) -> bytes:
    """Center-crop to square, resize to `size`, emit a baseline JFIF JPEG.

    Honors EXIF orientation, composites transparency over black, and when
    `max_bytes` is set steps quality down so the JPEG fits the charger's slot
    budget. Needs Pillow. `covers list` / `covers select` do not import this
    module.
    """
    try:
        from PIL import Image, ImageOps
    except ImportError as exc:
        raise SystemExit(
            "Pillow is required to crop a cover. "
            "Install with: .venv/bin/pip install -r requirements.txt"
        ) from exc

    if isinstance(source, (bytes, bytearray)):
        image = Image.open(io.BytesIO(source))
    else:
        image = Image.open(source)
    image = ImageOps.exif_transpose(image)
    if image.mode in ("RGBA", "LA") or (image.mode == "P" and "transparency" in image.info):
        rgba = image.convert("RGBA")
        bg = Image.new("RGB", rgba.size, (0, 0, 0))
        bg.paste(rgba, mask=rgba.getchannel("A"))
        image = bg
    else:
        image = image.convert("RGB")
    width, height = image.size
    side = min(width, height)
    left = (width - side) // 2
    top = (height - side) // 2
    image = image.crop((left, top, left + side, top + side))
    if image.size != (size, size):
        image = image.resize((size, size), Image.Resampling.LANCZOS)

    data = _encode_jpeg(image, quality)
    if max_bytes is None or len(data) <= max_bytes:
        return data

    def fit_range(lo: int, hi: int) -> bytes | None:
        best: bytes | None = None
        while lo <= hi:
            mid = (lo + hi) // 2
            cand = _encode_jpeg(image, mid)
            if len(cand) <= max_bytes:
                best = cand
                lo = mid + 1
            else:
                hi = mid - 1
        return best

    hi1 = quality - 1
    lo1 = max(1, min(MIN_QUALITY, hi1))
    for lo, hi in ((lo1, hi1), (1, lo1 - 1)):
        if lo <= hi:
            best = fit_range(lo, hi)
            if best is not None:
                return best
    raise ValueError(f"encoded JPEG exceeds {max_bytes}-byte limit")
