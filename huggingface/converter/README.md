---
language:
  - ru
license: other
library_name: custom
pipeline_tag: translation
datasets:
  - StafLoker/media-titles-ru-en
metrics:
  - accuracy
tags:
  - transliteration
  - cyrillic
  - n-gram
model-index:
  - name: media-titles-transliterated-russian-converter
    results:
      - task:
          type: translation
          name: Latin to Cyrillic transliteration
        dataset:
          name: Media titles RU/EN, Russian test titles, passport spelling
          type: StafLoker/media-titles-ru-en
          split: test
        metrics:
          - type: accuracy
            name: Exact titles
            value: 0.9494
---

# Media titles transliterated Russian converter

A character n-gram model that writes a short Russian title given in Latin letters back in Cyrillic.
Made for [JFMO](https://github.com/StafLoker/jellyfin-format-media-organizer).

## Usage

```python
import sys

from huggingface_hub import snapshot_download

repository = snapshot_download("StafLoker/media-titles-transliterated-russian-converter")
sys.path.append(f"{repository}/tools")
from converter import Converter

converter = Converter(f"{repository}/weights")
converter.to_cyrillic("Bolshaya farma")          # 'Большая фарма'
converter.to_cyrillic("Podslushano v Rybinske")  # 'Подслушано в Рыбинске'
converter.to_cyrillic("Chuzhoy II")              # 'Чужой II'
```

It does not tell the language: give it titles that are Russian, for example those of the
[transliterated Russian detector](https://huggingface.co/StafLoker/media-titles-transliterated-russian-detector).

A Latin spelling has several readings (`sh` is ш, or с and х; a soft sign is usually not written). The model walks the
word, keeps the 4 cheapest Cyrillic beginnings at each position and returns the cheapest word; ties go to the first in
the alphabet. The cost of a letter after the 6 letters before it is read from the table; while the table lacks that
n-gram, its first letter is removed at a cost of 4 (stupid backoff). A cost is `-ln(probability) / 0.25`, rounded.

Capitals, digits, punctuation and hyphens are kept. Capital `I`, `V`, `X` are a Roman numeral and stay, except a single
`I` or `V` followed by another word, which is и or в (`Voyna I Mir`).

## Model summary

| Property                | Value                                  |
| ----------------------- | -------------------------------------- |
| Model                   | One table of costs, n-grams up to 7    |
| Smoothing               | Stupid backoff, cost 4                 |
| Search                  | Beam of 4                              |
| Entries                 | 195,762                                |
| Size                    | 298 KB                                 |
| Dependencies to convert | none                                   |
| Speed in Python         | about 0.1 ms per title (Apple silicon) |

## Training

| Property             | Value                                                                                                                          |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Data                 | [media-titles-ru-en](https://huggingface.co/datasets/StafLoker/media-titles-ru-en), Russian titles of the train split, 195,959 |
| Counted              | Cyrillic words, by occurrence, `ё` as `е`                                                                                      |
| Chosen on validation | order 4 to 7, pruning 0 to 25, beam 1 to 32                                                                                    |
| Pruned               | n-grams whose cost is about the one that backing off gives                                                                     |
| Rule                 | smallest file within 1 point of the best exact titles                                                                          |

![Accuracy against size](assets/accuracy_and_size.png)

![Accuracy and time by beam width](assets/beam_width.png)

## Results

Russian titles of the test split, written in Latin letters by rule: «Хороший» is `Khoroshiy` (passport), `Horoshii`
(scene, as releases are often named) or `Horoshij` (ISO, the column of the dataset).

- **Exact titles:** the whole string equals the original, ignoring case and with `ё` equal to `е`.
- **Exact words:** share of the Cyrillic words that are right.
- **Unseen words:** the same for words that are not in the train split.

`rules` gives each Latin piece one fixed reading; `dictionary + rules` first looks the word up in a dictionary of train
words that have a letter the rules cannot guess. Both split titles as the converter does.

| Passport and scene, mean | rules | dictionary + rules | n-gram    |
| ------------------------ | ----- | ------------------ | --------- |
| Exact titles             | 58.8% | 87.7%              | **94.8%** |
| Exact words              | 82.1% | 95.4%              | **98.1%** |
| Unseen words             | 76.5% | 76.2%              | **89.2%** |

| Exact titles          | rules | dictionary + rules | n-gram    |
| --------------------- | ----- | ------------------ | --------- |
| Test, passport        | 66.4% | 89.5%              | **94.9%** |
| Test, scene           | 51.1% | 85.8%              | **94.6%** |
| Test, ISO (not tuned) | 89.7% | 92.0%              | **96.6%** |

![Accuracy by method and spelling](assets/accuracy.png)

![Accuracy by times a word was seen](assets/seen_words.png)

## Limitations

- The Latin text of the evaluation is generated by rule, not taken from real release names, which mix schemes and drop
  letters. The numbers are those of clean spellings.
- A word with two valid readings is decided by the model alone, without looking at neighbour words: `Moi` gives «Мой»,
  not «Мои».
- The output writes `е` for `ё`.
- A closing quote right after a consonant is read as a soft sign.

## Files

| File                                                            | Content                                                                           |
| --------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| `weights/cyrillic.bin.gz`                                       | Number of n-grams (4 bytes), then their lengths, letters and costs, one byte each |
| `tools/converter.py`                                            | Reads the table and converts a title                                              |
| `notebooks/media_titles_transliterated_russian_converter.ipynb` | Training and evaluation                                                           |

The n-grams are sorted. A length is the letters shared with the previous n-gram × 16 + the new letters; a letter is its
place in `$^абв...я`, where `^` pads the start of a word and `$` ends it.

## License

`other`: the table is computed from the [dataset](https://huggingface.co/datasets/StafLoker/media-titles-ru-en),
which is for non-commercial use.

## References

- [JFMO](https://github.com/StafLoker/jellyfin-format-media-organizer)
- [Transliterated Russian detector](https://huggingface.co/StafLoker/media-titles-transliterated-russian-detector)

## Authors

[StafLoker](https://stafloker.name) · [GitHub](https://github.com/StafLoker)
