from collections import Counter
from math import prod
from pathlib import Path

# INPUT_PATH = Path("src/2026/day01/input.txt")
INPUT_PATH = Path("src/2026/day01/example.txt")


def read_numbers(path: Path) -> list[int]:
    return [int(value) for value in path.read_text(encoding="utf-8").split()]


def main() -> None:
    numbers = read_numbers(INPUT_PATH)
    frequencies = Counter(numbers).most_common()

    most_frequent = [value for value, _ in frequencies[:3]]
    least_frequent = [value for value, _ in frequencies[-3:]]

    result_a = prod(most_frequent)
    result_b = prod(least_frequent)

    print(f"a {result_a}")
    print(f"b {result_b}")


if __name__ == "__main__":
    main()
