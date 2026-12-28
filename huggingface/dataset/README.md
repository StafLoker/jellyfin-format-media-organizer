---
pretty_name: Media titles RU/EN
language:
  - ru
  - en
license: other
task_categories:
  - text-classification
size_categories:
  - 100K<n<1M
tags:
  - transliteration
  - language-identification
  - movies
  - tv-series
configs:
  - config_name: default
    data_files:
      - split: train
        path: data/train.parquet
      - split: validation
        path: data/validation.parquet
      - split: test
        path: data/test.parquet
---

# Media titles RU/EN

Titles of movies and series in Russian and in English, to tell transliterated Russian from English in release names
such as `Bolshaya.farma.S01.mkv`. Used by [JFMO](https://github.com/StafLoker/jellyfin-format-media-organizer) to train
its [detector](https://huggingface.co/StafLoker/media-titles-transliterated-russian-detector).

![Titles per language, version 1 and version 2](assets/balance.png)

## Usage

```python
from datasets import load_dataset

titles = load_dataset("StafLoker/media-titles-ru-en")  # train, validation, test
```

## Dataset summary

| Property              | Value                                        |
| --------------------- | -------------------------------------------- |
| Titles                | 490,166, half Russian and half English       |
| Types                 | 408,644 movies, 76,998 series, 4,524 unknown |
| Words per title, mean | 2.9 Russian, 3.3 English                     |
| Format                | Parquet                                      |

| Split      | Titles  | Russian | English |
| ---------- | ------- | ------- | ------- |
| train      | 392,050 | 195,959 | 196,091 |
| validation | 48,876  | 24,464  | 24,412  |
| test       | 49,240  | 24,660  | 24,580  |

![Titles per language in each split](assets/splits.png)

![Words per title, by language and split](assets/words.png)

## How it was built

[`notebooks/media_titles_ru_en.ipynb`](notebooks/media_titles_ru_en.ipynb) downloads the sources, cleans and
deduplicates the titles, balances the two languages and splits them by a hash of the Latin spelling.

- Removed: plain numbers, episode placeholders, other scripts and 6,920 spellings shared by both languages.
- Removed by review: 4,193 titles that a language model judged mislabelled (`notebooks/exclude_v1.tsv`).

![Title length and rows by type](assets/distributions.png)

## Limitations

- The English side still holds some non-English titles written in ASCII.
- Only titles a model failed on were reviewed, so the test split is easier than unreviewed data.
- A spelling is in one split only, but ignoring the numbers in them 3,398 titles (sequels, mostly) are in more than one.
- Russian titles are shorter than English ones: 2.9 words against 3.3 on average.

## Dataset structure

```
data/         train.parquet, validation.parquet, test.parquet
notebooks/    media_titles_ru_en.ipynb and exclude_v1.tsv
assets/       figures of this card
```

One row per title:

```json
{"title": "Жемчуг дракона", "language": "ru", "title_translit": "Zhemchug drakona", "type": "tv series"}
```

| Column           | Content                                     |
| ---------------- | ------------------------------------------- |
| `title`          | Title as published                          |
| `language`       | `ru` or `en`                                |
| `title_translit` | ISO-style Latin spelling; `null` for English titles |
| `type`           | `movie`, `tv series`, or `null` when unknown |

## Sources

| Source                                                                                                                 | Russian rows | English rows | License                                                                |
| ---------------------------------------------------------------------------------------------------------------------- | ------------ | ------------ | ---------------------------------------------------------------------- |
| [media-transliterated v1](https://www.kaggle.com/datasets/stafloker/media-transliterated): Wikipedia plots, Kion, IMDb | 116,040      | 245,083      | that of each origin                                                    |
| [Kinopoisk catalog](https://huggingface.co/datasets/opex792/kinopoisk), a third-party dump                             | 116,501      | 0            | **none stated**                                                        |
| [Wikidata](https://www.wikidata.org)                                                                                   | 7,268        | 0            | CC0                                                                    |
| [IMDb non-commercial datasets](https://developer.imdb.com/non-commercial-datasets/)                                    | 5,274        | 0            | personal and non-commercial use; IMDb does not allow republishing them |

## License

`other`: each source keeps its own, see [Sources](#sources).

## Authors

[StafLoker](https://stafloker.name) · [GitHub](https://github.com/StafLoker)
