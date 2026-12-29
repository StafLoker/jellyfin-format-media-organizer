"""Write a transliterated Russian title in Cyrillic with the n-gram model of this repository.

    from converter import Converter

    Converter("weights").to_cyrillic("Bolshaya farma")  # 'Большая фарма'

A Latin spelling has several readings (`sh` is ш, or с and х): the one that looks most like a
Russian word, by the costs of its n-grams, wins.
"""
from __future__ import annotations

import gzip
import heapq
import math
import re
from operator import itemgetter
from pathlib import Path

__all__ = ["Converter"]

BEAM = 4
BACKOFF = 4
ALPHABET = "$^" + "".join(map(chr, range(ord("а"), ord("я") + 1)))

LETTERS = {
    "a": "а", "b": "б", "v": "в", "g": "г", "d": "д", "e": "еэ", "z": "з", "i": "ий", "j": "й",
    "k": "к", "l": "л", "m": "м", "n": "н", "o": "о", "p": "п", "r": "р", "s": "с", "t": "т",
    "u": "у", "f": "ф", "h": "х", "c": "ц", "y": "йы", "w": "в", "q": "к", "'": "ьъ",
    "zh": "ж", "kh": "х", "ts": "ц", "ch": "ч", "sh": "ш", "shch": "щ", "sch": "щ",
    "yu": "ю", "ya": "я", "yo": "е", "ju": "ю", "ja": "я", "jo": "е",
}
CONSONANTS = "бвгдзклмнпрстфхцчшщж"
# A soft or hard sign is often not written, so any consonant may carry one.
OPTIONS = {
    latin: tuple(letter + sign for letter in letters for sign in (("", "ь", "ъ") if letter in CONSONANTS else ("",)))
    for latin, letters in LETTERS.items()
} | {"x": ("кс",)}
LONGEST = max(map(len, OPTIONS))

# An apostrophe is a soft or hard sign, unless it ends a word after a vowel: then it closes a quote.
_WORD = re.compile(r"[A-Za-z](?:[A-Za-z]|'(?=[A-Za-z])|(?<![aeiouyAEIOUY])')*")
_NUMERAL = re.compile(r"[IVX]+")
_WORD_FOLLOWS = re.compile(r"[ ._]+[A-Za-z]")


class Converter:
    """A character n-gram model of Russian words and a search over the readings of a Latin word."""

    def __init__(self, weights: str | Path) -> None:
        self._costs = _load(Path(weights) / "cyrillic.bin.gz")
        self._history = max(map(len, self._costs)) - 1
        self._words: dict[str, str] = {}

    def to_cyrillic(self, title: str) -> str:
        """The title with its Latin words in Cyrillic; everything else stays where it is."""
        return _WORD.sub(self._convert, title)

    def _convert(self, match: re.Match[str]) -> str:
        word = match[0]
        converted = word
        if not _is_numeral(word, match.string[match.end():]):
            latin = word.lower()
            if latin not in self._words:
                self._words[latin] = self._decode(latin)
            converted = _cased(self._words[latin], word)
        return converted

    def _decode(self, latin: str) -> str:
        """The cheapest Cyrillic word among the readings, by beam search. Ties go to the first in the alphabet."""
        start = "^" * self._history
        states: list[dict[str, int]] = [{} for _ in range(len(latin) + 1)]
        states[0][""] = 0
        for at in range(len(latin)):
            for written, cost in heapq.nsmallest(BEAM, states[at].items(), key=itemgetter(1, 0)):
                for end in range(at + 1, min(at + LONGEST, len(latin)) + 1):
                    for option in OPTIONS.get(latin[at:end], ()):
                        history, total = (start + written)[-self._history:], cost
                        for letter in option:
                            total += self._cost(history + letter)
                            history = history[1:] + letter
                        if total < states[end].get(written + option, math.inf):
                            states[end][written + option] = total
        finished = [
            (cost + self._cost((start + written)[-self._history:] + "$"), written) for written, cost in states[-1].items()
        ]
        return min(finished, default=(0, latin))[1]

    def _cost(self, gram: str) -> int:
        """Cost of the last letter: while the table lacks the n-gram, shorten it and pay for it."""
        paid = 0
        while gram not in self._costs:
            gram = gram[1:]
            paid += BACKOFF
        return paid + self._costs[gram]


def _is_numeral(word: str, rest: str) -> bool:
    """A sequel number such as II. A single I or V before another word is the word и or в."""
    return bool(_NUMERAL.fullmatch(word)) and (len(word) > 1 or word == "X" or not _WORD_FOLLOWS.match(rest))


def _cased(word: str, like: str) -> str:
    if len(like) > 1 and like.isupper():
        word = word.upper()
    elif like[0].isupper():
        word = word[:1].upper() + word[1:]
    return word


def _load(path: Path) -> dict[str, int]:
    """Read the number of n-grams and the columns of lengths, letters and costs."""
    data = gzip.decompress(path.read_bytes())
    number = int.from_bytes(data[:4], "big")
    costs, gram, at = {}, "", 4 + number
    for length, cost in zip(data[4:at], data[-number:]):
        shared, new = divmod(length, 16)
        gram = gram[:shared] + "".join(ALPHABET[letter] for letter in data[at : at + new])
        at += new
        costs[gram] = cost
    return costs
