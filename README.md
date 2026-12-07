# Advent of Code

My solutions for Advent of Code year-over-year.

The intent is to use a unique language each year, as I view Advent of Code
as an excuse to try new things each.

Happy Holidays!

## Running Solutions

The Go years (2025 and 2026) have [mise](https://mise.jdx.dev) tasks at the
repository root. The year defaults to 2026. Pass `--year` (or set `AOC_YEAR`)
to pick another year.

```sh
mise install                  # Go plus the shell linters
mise run main 2               # go run 2026/Day 2 against its input.txt
mise run main 3 --year 2025   # same, for 2025
mise run test 2               # go test for 2026 Day 2
mise run test 2 -v -r Part2   # verbose, only tests matching "Part2"
mise run test                 # every 2026 day
mise run check                # lint the task scripts, then run every test
```

## Solutions

### 2025

I lied, 2025 is my first *real* attempt given I am actually participating during
the holiday season as the question release. This year, I am taking a stab at Golang!

### 2024

2024 was my first stab at Advent of Code, I decided to use JavaScript. I've
played around with PowerShell, Python, .NET, and Java over the years - but in a
JavaScript infested reality, have 0 experience only hurts me, it's time!
