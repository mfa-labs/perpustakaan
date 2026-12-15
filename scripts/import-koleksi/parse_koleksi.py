#!/usr/bin/env python3
"""Parse the library collection PDFs (doc/koleksi-buku/*.pdf) into a CSV.

The PDFs are printed inventory sheets laid out in columns (NO | JUDUL BUKU |
PENGARANG | PENERBIT | JML HAL | ...). They have no ruling lines, so columns are
recovered from the x-position of the header row of each page: every word is
bucketed into the column whose anchor is the closest one to its left.

Numeric columns (page count, exemplar count, year) are printed as separate
blocks in these sheets rather than on the same line as the title, so they are
aligned back to the rows positionally and only used when the number of values
matches the number of rows exactly.

Usage:
    python3 parse_koleksi.py [--dir DIR] [--out review.csv]
"""

from __future__ import annotations

import argparse
import csv
import os
import re
import sys
from collections import Counter

import fitz

# Dewey golongan -> category name used in the database.
CATEGORIES = {
    "000": "000 - Bidang Umum",
    "100": "100 - Filsafat & Psikologi",
    "200": "200 - Agama",
    "300": "300 - Ilmu Sosial",
    "400": "400 - Bahasa",
    "500": "500 - Ilmu Murni",
    "700": "700 - Kesenian & Rekreasi",
    "800": "800 - Kesusastraan",
    "900": "900 - Sejarah",
}

HEADER_ANCHORS = [
    ("no", ("NO",)),
    ("judul", ("JUDUL",)),
    ("pengarang", ("PENGARANG",)),
    ("penerbit", ("PENERBIT",)),
    ("hal", ("JML", "JUM", "HAL")),
    ("isi", ("ISI",)),
    ("eksemplar", ("EXSEMPLAR", "EXAMPLAR", "EXEMPLAR", "EXSEMPlAR")),
    ("banyak", ("BANYAK",)),
    ("tahun", ("TAHUN", "THN", "TAHUN.")),
]

LINE_TOLERANCE = 3.0


def get_lines(page):
    """Group the page's words into visual lines, top to bottom."""
    words = sorted(page.get_text("words"), key=lambda w: (w[1], w[0]))
    lines = []
    for w in words:
        if lines and abs(w[1] - lines[-1]["y"]) <= LINE_TOLERANCE:
            lines[-1]["words"].append(w)
        else:
            lines.append({"y": w[1], "words": [w]})
    for line in lines:
        line["words"].sort(key=lambda w: w[0])
        line["text"] = " ".join(w[4] for w in line["words"])
    return lines


def header_anchors(line):
    """Return {column: x} when the line is a table header, else None."""
    anchors = {}
    for w in line["words"]:
        token = w[4].upper().strip(".:,")
        for column, names in HEADER_ANCHORS:
            if token in names and column not in anchors:
                # "JML HAL" spans two words in the same column: keep the leftmost.
                anchors[column] = w[0]
    if "judul" in anchors and "pengarang" in anchors:
        return anchors
    return None


def bucket_of(x, ordered):
    """Pick the column whose anchor is the closest one to the left of x."""
    chosen = ordered[0][0]
    for column, anchor_x in ordered:
        if x + 2.0 >= anchor_x:
            chosen = column
        else:
            break
    return chosen


def assign(line, ordered):
    """Distribute a line's words over the columns."""
    cells = {}
    for w in line["words"]:
        column = bucket_of(w[0], ordered)
        cells.setdefault(column, []).append(w[4])
    return {k: " ".join(v).strip() for k, v in cells.items()}


def clean(text):
    text = re.sub(r"\s+", " ", text or "").strip()
    return text


def norm_key(text):
    """Normalise a field for duplicate detection."""
    text = (text or "").upper()
    text = re.sub(r"[^A-Z0-9 ]+", " ", text)
    return re.sub(r"\s+", " ", text).strip()


def parse_golongan(doc, filename):
    for page in doc:
        text = page.get_text("text")
        m = re.search(r"GOLONGAN\s+([0-9O]{3})\b", text, re.IGNORECASE)
        if m:
            code = m.group(1).upper().replace("O", "0")
            if code in CATEGORIES:
                return code
    m = re.match(r"(\d{3})", os.path.basename(filename))
    if m and m.group(1) in CATEGORIES:
        return m.group(1)
    return None


def parse_file(path):
    """Parse one PDF. Returns (golongan_code, rows, numeric_columns)."""
    doc = fitz.open(path)
    golongan = parse_golongan(doc, path)
    rows = []
    numbers = {}  # column -> [values in reading order]

    # The column layout is the same on every page of a sheet but the header row
    # is only printed once (at the top of the first page), so the anchors are
    # carried from page to page and refreshed whenever a header shows up again.
    ordered = None
    # Sheets print the exemplar/page-count columns as a second block after the
    # title table. Its header carries numeric column names only, and its rows
    # look like "<qty> <annotation> <copies> <year>" — they must never be read as
    # book titles.
    numbers_mode = False

    for page in doc:
        lines = get_lines(page)
        index = 0
        while index < len(lines):
            line = lines[index]
            anchors = header_anchors(line)

            if anchors:
                present = [c for c in CATEGORIES_ORDER if c in anchors]
                # Keep header order stable even when a column is missing.
                ordered = [(c, anchors[c]) for c in present]
                numbers_mode = False
                index += 1
                continue

            # A second header fragment such as "HAL ISI EXSEMPLAR Banyak Examplar"
            # carries anchors for the numeric columns only.
            fragment = {
                c: w[0]
                for w in line["words"]
                for c, names in HEADER_ANCHORS
                if w[4].upper().strip(".:,") in names and c not in ("no", "judul", "pengarang", "penerbit")
            }
            if fragment and not re.search(r"\d", line["text"].strip()):
                if ordered is not None:
                    merged = dict(ordered)
                    merged.update(fragment)
                    ordered = [(c, merged[c]) for c in CATEGORIES_ORDER if c in merged]
                numbers_mode = True
                index += 1
                continue

            if ordered is None:
                index += 1
                continue

            cells = assign(line, ordered)
            no = clean(cells.get("no", ""))
            judul = clean(cells.get("judul", ""))

            if (
                not numbers_mode
                and re.fullmatch(r"\d+", no)
                and len(judul) >= 2
                and re.search(r"[A-Za-z]", judul)
            ):
                rows.append(
                    {
                        "no": int(no),
                        "judul": judul,
                        "pengarang": clean(cells.get("pengarang", "")),
                        "penerbit": clean(cells.get("penerbit", "")),
                        "hal": clean(cells.get("hal", "")),
                        "isi": clean(cells.get("isi", "")),
                        "eksemplar": clean(cells.get("eksemplar", "")),
                        "banyak": clean(cells.get("banyak", "")),
                        "tahun": clean(cells.get("tahun", "")),
                        "page": page.number,
                    }
                )
            else:
                # Value-only lines feed the numeric columns.
                for column in ("hal", "isi", "eksemplar", "banyak", "tahun"):
                    value = clean(cells.get(column, ""))
                    if re.fullmatch(r"\d{1,4}", value):
                        numbers.setdefault(column, []).append(int(value))

            index += 1

    doc.close()
    return golongan, rows, numbers


CATEGORIES_ORDER = ["no", "judul", "pengarang", "penerbit", "hal", "isi", "eksemplar", "banyak", "tahun"]


def to_int(value, low, high):
    if not value or not value.isdigit():
        return None
    n = int(value)
    return n if low <= n <= high else None


def merge_duplicates(rows, golongan):
    """Merge rows with the same (title, author, publisher) inside one golongan."""
    merged = {}
    order = []
    for row in rows:
        key = (golongan, norm_key(row["judul"]), norm_key(row["pengarang"]), norm_key(row["penerbit"]))
        if key in merged:
            target = merged[key]
            target["stock"] += row["stock"]
            target["duplicates"] += 1
            if not target["page_count"]:
                target["page_count"] = row["page_count"]
            if not target["year"]:
                target["year"] = row["year"]
        else:
            merged[key] = dict(row)
            merged[key]["duplicates"] = 0
            order.append(key)
    return [merged[k] for k in order]


def main():
    here = os.path.dirname(os.path.abspath(__file__))
    default_dir = os.path.normpath(os.path.join(here, "..", "..", "doc", "koleksi-buku"))

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dir", default=default_dir, help="folder berisi PDF koleksi")
    parser.add_argument("--out", default=os.path.join(here, "review.csv"), help="CSV hasil parse")
    args = parser.parse_args()

    pdfs = sorted(f for f in os.listdir(args.dir) if f.lower().endswith(".pdf"))
    if not pdfs:
        sys.exit(f"tidak ada PDF di {args.dir}")

    all_rows = []
    report = []

    for name in pdfs:
        path = os.path.join(args.dir, name)
        golongan, rows, numbers = parse_file(path)
        if golongan is None:
            report.append(f"  !! {name}: golongan tidak dikenali, dilewati")
            continue

        # Align numeric blocks positionally, only when counts match exactly.
        hal = numbers.get("hal", [])
        eks = numbers.get("eksemplar", []) or numbers.get("isi", [])
        banyak = numbers.get("banyak", [])
        aligned_hal = len(hal) == len(rows)
        aligned_eks = len(eks) == len(rows)
        aligned_banyak = len(banyak) == len(rows)

        for i, row in enumerate(rows):
            row["golongan"] = golongan
            row["category"] = CATEGORIES[golongan]
            # Page count may already sit on the row itself.
            inline_hal = to_int(row.pop("hal"), 1, 9999)
            row["page_count"] = inline_hal or (hal[i] if aligned_hal else None)
            inline_eks = to_int(row.pop("eksemplar"), 1, 999)
            if inline_eks:
                row["stock"] = inline_eks
            elif aligned_eks:
                row["stock"] = eks[i]
            elif aligned_banyak and banyak[i]:
                row["stock"] = banyak[i]
            else:
                row["stock"] = 1
            row["year"] = to_int(row.pop("tahun"), 1900, 2100) or 0
            row.pop("isi", None)
            row.pop("banyak", None)
            row.pop("page", None)

        before = len(rows)
        merged = merge_duplicates(rows, golongan)
        all_rows.extend(merged)
        report.append(
            f"  {name:42s} {CATEGORIES[golongan]:26s} baris={before:4d} "
            f"gabung={len(merged):4d} hal_ok={'y' if aligned_hal else 'n'} "
            f"eks_ok={'y' if aligned_eks else 'n'}"
        )

    with open(args.out, "w", newline="", encoding="utf-8") as fh:
        writer = csv.writer(fh)
        writer.writerow(["category", "title", "author", "publisher", "year", "page_count", "stock", "duplicates"])
        for row in all_rows:
            writer.writerow([
                row["category"], row["judul"], row["pengarang"], row["penerbit"],
                row["year"], row["page_count"] or "", row["stock"], row["duplicates"],
            ])

    print("Ringkasan parse")
    print("\n".join(report))
    with_stock = sum(1 for r in all_rows if r["stock"] > 1)
    with_pages = sum(1 for r in all_rows if r["page_count"])
    with_year = sum(1 for r in all_rows if r["year"])
    print(f"\nTotal judul setelah digabung: {len(all_rows)}")
    print(f"  stok > 1            : {with_stock}")
    print(f"  jumlah halaman terisi: {with_pages}")
    print(f"  tahun terisi         : {with_year}")
    dupes = sum(r["duplicates"] for r in all_rows)
    print(f"  baris duplikat digabung: {dupes}")

    short = [r for r in all_rows if len(r["judul"]) < 4]
    noauthor = [r for r in all_rows if not r["pengarang"]]
    nopub = [r for r in all_rows if not r["penerbit"]]
    print(f"  judul sangat pendek  : {len(short)}")
    print(f"  pengarang kosong     : {len(noauthor)}")
    print(f"  penerbit kosong      : {len(nopub)}")
    if short:
        print("  contoh judul pendek  :", [r["judul"][:30] for r in short[:8]])
    print(f"\nCSV: {args.out}")


if __name__ == "__main__":
    main()
