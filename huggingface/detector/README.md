---
language:
  - ru
  - en
license: other
library_name: custom
pipeline_tag: text-classification
datasets:
  - StafLoker/media-titles-ru-en
metrics:
  - accuracy
tags:
  - transliteration
  - language-identification
  - n-gram
model-index:
  - name: media-titles-transliterated-russian-detector
    results:
      - task:
          type: text-classification
        dataset:
          name: Media titles RU/EN, test split, passport spelling
          type: StafLoker/media-titles-ru-en
          split: test
        metrics:
          - type: accuracy
            value: 0.9892
---

# Media titles transliterated Russian detector

Character n-gram models that tell whether a short title is Russian written in Latin letters or English.
Used by [JFMO](https://github.com/StafLoker/jellyfin-format-media-organizer).

## Usage

```python
import sys

from huggingface_hub import snapshot_download

repository = snapshot_download("StafLoker/media-titles-transliterated-russian-detector")
sys.path.append(f"{repository}/tools")
from detector import Detector

detector = Detector(f"{repository}/weights")
detector.is_russian("Bolshaya farma")  # True
detector.is_russian("The Accountant")  # False
detector.margin("Up")                  # -2.53: negative means English
```

Score of a title: lowercase it, add 4 spaces before and 1 after, and average over each following character
`log((count + 0.1) / (total + 0.1 * 100))`. The higher of the two languages wins.

## Model summary

| Property              | Value                                         |
| --------------------- | --------------------------------------------- |
| Model                 | Two tables of counts, context of 4 characters |
| Smoothing             | Add-alpha, alpha 0.1, alphabet 100            |
| Entries               | 695,445                                       |
| Size                  | 1.5 MB                                        |
| Dependencies to score | none                                          |

## Training

| Property             | Value                                                                                                           |
| -------------------- | --------------------------------------------------------------------------------------------------------------- |
| Data                 | [media-titles-ru-en](https://huggingface.co/datasets/StafLoker/media-titles-ru-en), train split, 392,050 titles |
| Spellings            | each Russian title written three ways (`ja`/`ya`, `sch`/`shch`, `j`/`y`)                                        |
| Chosen on validation | order 2 to 4, alpha 0.01 to 1, minimum count 1 to 3                                                             |

![Accuracy with one and three spellings](assets/spellings.png)

![Accuracy by order and smoothing](assets/order_and_smoothing.png)

![Accuracy by training size](assets/learning_curve.png)

## Results

n-gram v1 is [the model of the previous JFMO](https://github.com/StafLoker/jellyfin-format-media-organizer/tree/v3.0.1/src/jfmo/transliteration/models), trained on the first version of the dataset; n-gram v2 is this one.
The three rows are the same test titles, with the Russian ones written in Latin letters in three ways: «Хороший» is
`Horoshij` (ISO), `Khoroshiy` (passport) or `Horoshii` (scene, as releases are often named).

| Accuracy | n-gram v1 | n-gram v2 |
| ----------------------- | ------ | ---------- |
| Test, ISO spelling      | 97.90% | **99.05%** |
| Test, passport spelling | 96.54% | **98.92%** |
| Test, scene spelling    | 95.78% | **98.84%** |

![Accuracy of both models](assets/accuracy.png)

On the test split, in the three spellings, precision and recall are between 98.7% and 99.4% for both languages.

![Confusion matrix](assets/confusion_matrix.png)

![Accuracy by title length and margin](assets/length_and_margin.png)

## Limitations

- Very short titles and words of both languages (`Loki`, `Solaris`) stay ambiguous.
- The test split is easier than raw data: rows a model failed on were reviewed and the mislabelled ones removed.

## Files

| File                                                           | Content                                                                                |
| -------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `weights/ru.bin.gz`, `weights/en.bin.gz`                       | Records of unsigned varints: context length, context, entries, then (character, count) |
| `tools/detector.py`                                            | Reads the tables and scores a title                                                    |
| `notebooks/media_titles_transliterated_russian_detector.ipynb` | Training and evaluation                                                                |

## License

`other`: the tables are counts over the [dataset](https://huggingface.co/datasets/StafLoker/media-titles-ru-en),
which is for non-commercial use.

## References

- [JFMO](https://github.com/StafLoker/jellyfin-format-media-organizer)
- [media-transliterated v1](https://www.kaggle.com/datasets/stafloker/media-transliterated)

## Authors

[StafLoker](https://stafloker.name) · [GitHub](https://github.com/StafLoker)
