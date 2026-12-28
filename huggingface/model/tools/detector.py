"""Tell whether a title is transliterated Russian with the n-gram tables of this repository.

    from detector import Detector

    Detector("weights").is_russian("Bolshaya farma")  # True

The tables are read as JFMO reads them: score a title under both languages, the higher wins.
"""
from __future__ import annotations

import gzip
import io
import math
from pathlib import Path

__all__ = ["Detector"]

ORDER = 4
ALPHA = 0.1
ALPHABET = 100


class Detector:
    """A Russian and an English character n-gram model."""

    def __init__(self, weights: str | Path) -> None:
        self._russian = _load(Path(weights) / "ru.bin.gz")
        self._english = _load(Path(weights) / "en.bin.gz")

    def margin(self, title: str) -> float:
        """Difference of the two scores: positive means Russian."""
        return _score(self._russian, title) - _score(self._english, title)

    def is_russian(self, title: str) -> bool:
        """Only a title of two or more ASCII characters can be a transliteration."""
        return len(title) >= 2 and title.isascii() and self.margin(title) > 0


def _score(model: dict[str, tuple[int, dict[str, int]]], title: str) -> float:
    text = " " * ORDER + title.lower() + " "
    total_log = 0.0
    for i in range(ORDER, len(text)):
        total, counts = model.get(text[i - ORDER : i], (0, {}))
        total_log += math.log((counts.get(text[i], 0) + ALPHA) / (total + ALPHA * ALPHABET))
    return total_log / (len(text) - ORDER)


def _load(path: Path) -> dict[str, tuple[int, dict[str, int]]]:
    data = gzip.decompress(path.read_bytes())
    stream = io.BytesIO(data)
    model = {}
    while stream.tell() < len(data):
        context = stream.read(_uvarint(stream)).decode()
        counts = {}
        for _ in range(_uvarint(stream)):
            char = chr(_uvarint(stream))
            counts[char] = _uvarint(stream)
        model[context] = (sum(counts.values()), counts)
    return model


def _uvarint(stream: io.BytesIO) -> int:
    number, shift, byte = 0, 0, 0x80
    while byte & 0x80:
        byte = stream.read(1)[0]
        number |= (byte & 0x7F) << shift
        shift += 7
    return number
