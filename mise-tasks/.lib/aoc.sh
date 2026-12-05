# shellcheck shell=bash
# Advent of Code helpers shared by the main/test tasks. Source after common.sh.

# Go years that follow the "<year>/Day <n>/" module layout.
AOC_GO_YEARS="2025 2026"

# aoc_require_go_year YEAR: die unless YEAR is a Go year with tasks support.
aoc_require_go_year() {
  local year="$1" y
  for y in $AOC_GO_YEARS; do
    [[ "$year" == "$y" ]] && return 0
  done
  die "Year '${year}' is not supported; pick one of: ${AOC_GO_YEARS}."
}

# aoc_day_dir YEAR DAY: print the absolute directory for a day, or die.
aoc_day_dir() {
  local year="$1" day="$2" dir
  [[ "$day" =~ ^[0-9]+$ ]] && ((10#$day >= 1 && 10#$day <= 25)) ||
    die "Day '${day}' is invalid; pass a number from 1 to 25."
  dir="$(project_root)/${year}/Day $((10#$day))"
  [[ -f "${dir}/go.mod" ]] ||
    die "No Go module at '${year}/Day $((10#$day))'. Days available for ${year}: $(aoc_list_days "$year" | tr '\n' ' ')"
  printf '%s\n' "$dir"
}

# aoc_list_days YEAR: print the day numbers with a Go module, ascending.
aoc_list_days() {
  local year="$1" d
  for d in "$(project_root)/${year}"/Day\ */; do
    [[ -f "${d}go.mod" ]] || continue
    d="${d%/}"
    printf '%s\n' "${d##*Day }"
  done | sort -n
}
