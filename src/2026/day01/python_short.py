from collections import Counter
from math import prod
from pathlib import Path

numbers = map(int, Path("src/2026/day01/example.txt").read_text().split())
ranked = Counter(numbers).most_common()

print("part_a:", prod(n for n, _ in ranked[:3]))
print("part_b:", prod(n for n, _ in ranked[-3:]))
