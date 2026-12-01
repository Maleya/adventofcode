# adventofcode

## Quickstart

From the repository root, set up a day:

```sh
go run ./cmd/aoc-fetch -year 2026 -day 1
```

Paste your personal puzzle input into `src/2026/day01/input.txt`, then run:

```sh
go run ./src/2026/day01
```

The solution template uses the example by default. Switch `load_file` to
`input` in `solution.go` when you are ready to use your puzzle input.

## Day setup

The command creates `src/2026/day01`, copies the
`src/2024/day00/solution.go` template, creates an empty `input.txt`, and
downloads the first example code block from the public puzzle page into
`example.txt`. No session cookie is needed. Download your personal puzzle
input separately and paste it into `input.txt`.

The year defaults to the current year. Existing files are never overwritten.
Puzzle pages can contain multiple code blocks, and the first is not always the
example input: check the result against the puzzle. To select a different block
when creating a day, pass `-example 2` (or another 1-based block number). If
`example.txt` already exists, move or remove it first to fetch a different
block. If the selected block is unavailable, the command reports an error;
you can create `example.txt` manually and run the command again.

`input.txt` is ignored by Git; do not commit your session cookie.