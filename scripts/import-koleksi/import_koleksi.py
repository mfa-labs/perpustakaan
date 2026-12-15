#!/usr/bin/env python3
"""Load the parsed collection CSV into the perpus SQLite database.

Reads review.csv produced by parse_koleksi.py, makes sure the nine Dewey
categories exist and inserts every book into `books`. The PDFs carry no ISBN,
so rows are stored with an empty ISBN (allowed since migration
0002_books_isbn_optional).

The import is deliberately not idempotent: it refuses to run when any target
category already holds books, so a second run cannot silently duplicate the
whole catalogue. Pass --reset to clear those categories first (their loans and
fines are removed too, by cascade).

Usage:
    python3 import_koleksi.py --dry-run
    python3 import_koleksi.py
    python3 import_koleksi.py --reset
"""

from __future__ import annotations

import argparse
import csv
import os
import shutil
import sqlite3
import sys
from datetime import datetime, timezone

HERE = os.path.dirname(os.path.abspath(__file__))
DEFAULT_CSV = os.path.join(HERE, "review.csv")
DEFAULT_DB = os.path.normpath(os.path.join(HERE, "..", "..", "data", "perpus.db"))

CATEGORIES = {
    "000 - Bidang Umum": "000 - Bidang Umum",
    "100 - Filsafat & Psikologi": "100 - Filsafat & Psikologi",
    "200 - Agama": "200 - Agama",
    "300 - Ilmu Sosial": "300 - Ilmu Sosial",
    "400 - Bahasa": "400 - Bahasa",
    "500 - Ilmu Murni": "500 - Ilmu Murni",
    "700 - Kesenian & Rekreasi": "700 - Kesenian & Rekreasi",
    "800 - Kesusastraan": "800 - Kesusastraan",
    "900 - Sejarah": "900 - Sejarah",
}


def slugify(value):
    """Mirror store.slugify: letters/digits kept, runs of anything else become one dash."""
    out = []
    last_dash = False
    for ch in value.strip().lower():
        if ch.isalnum():
            out.append(ch)
            last_dash = False
        elif not last_dash and out:
            out.append("-")
            last_dash = True
    return "".join(out).strip("-")


def now_string():
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def read_rows(path):
    with open(path, newline="", encoding="utf-8") as fh:
        rows = list(csv.DictReader(fh))
    unknown = {r["category"] for r in rows} - set(CATEGORIES)
    if unknown:
        sys.exit(f"kategori tidak dikenal di CSV: {sorted(unknown)}")
    return rows


def ensure_categories(cur, now):
    ids = {}
    for name in CATEGORIES:
        cur.execute("SELECT id FROM categories WHERE name = ?", (name,))
        found = cur.fetchone()
        if found:
            ids[name] = found[0]
            continue
        cur.execute(
            "INSERT INTO categories (name, slug, created_at, updated_at) VALUES (?, ?, ?, ?)",
            (name, slugify(name), now, now),
        )
        ids[name] = cur.lastrowid
    return ids


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--csv", default=DEFAULT_CSV, help="CSV hasil parse")
    parser.add_argument("--db", default=DEFAULT_DB, help="path database SQLite")
    parser.add_argument("--reset", action="store_true", help="hapus dulu buku di 9 kategori tujuan")
    parser.add_argument("--dry-run", action="store_true", help="hitung saja, jangan tulis")
    args = parser.parse_args()

    if not os.path.exists(args.db):
        sys.exit(f"database tidak ditemukan: {args.db}")
    rows = read_rows(args.csv)
    if not rows:
        sys.exit("CSV kosong")

    if not args.dry_run:
        stamp = datetime.now().strftime("%Y%m%d-%H%M%S")
        backup = f"{args.db}.bak-{stamp}"
        shutil.copy2(args.db, backup)
        print(f"backup: {backup}")

    conn = sqlite3.connect(args.db, timeout=10)
    conn.execute("PRAGMA foreign_keys = ON")
    cur = conn.cursor()

    now = now_string()
    ids = ensure_categories(cur, now)

    counts = {name: cur.execute("SELECT COUNT(*) FROM books WHERE category_id = ?", (cid,)).fetchone()[0]
              for name, cid in ids.items()}
    occupied = {name: n for name, n in counts.items() if n}
    if occupied and not args.reset:
        conn.close()
        detail = ", ".join(f"{k}={v}" for k, v in occupied.items())
        sys.exit(
            "kategori tujuan sudah berisi buku "
            f"({detail}). Jalankan dengan --reset untuk menggantinya."
        )
    if occupied:
        placeholders = ",".join("?" * len(ids))
        removed = sum(counts.values())
        cur.execute(
            f"DELETE FROM books WHERE category_id IN ({placeholders})",
            list(ids.values()),
        )
        print(f"--reset: {removed} buku lama dihapus (pinjaman/denda terkait ikut terhapus)")

    inserted = 0
    for row in rows:
        page_count = int(row["page_count"]) if row["page_count"] else None
        cur.execute(
            """
            INSERT INTO books (category_id, title, author, publisher, year, isbn,
                               edition, language, page_count, cover_image, synopsis,
                               stock, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, '', NULL, 'Indonesia', ?, NULL, NULL, ?, ?, ?)
            """,
            (
                ids[row["category"]],
                row["title"].strip(),
                row["author"].strip(),
                row["publisher"].strip(),
                int(row["year"] or 0),
                page_count,
                max(1, int(row["stock"] or 1)),
                now,
                now,
            ),
        )
        inserted += 1

    if args.dry_run:
        conn.rollback()
        print(f"DRY-RUN: tidak ada perubahan. {inserted} baris siap diimpor.")
    else:
        conn.commit()
        print(f"import selesai: {inserted} buku ditambahkan")

    print("\nJumlah buku per kategori sekarang:")
    total = 0
    for name, cid in ids.items():
        n = cur.execute("SELECT COUNT(*) FROM books WHERE category_id = ?", (cid,)).fetchone()[0]
        total += n
        print(f"  {name:28s} {n:5d}")
    print(f"  {'TOTAL':28s} {total:5d}")
    print(f"  {'seluruh katalog':28s} {cur.execute('SELECT COUNT(*) FROM books').fetchone()[0]:5d}")
    conn.close()


if __name__ == "__main__":
    main()
