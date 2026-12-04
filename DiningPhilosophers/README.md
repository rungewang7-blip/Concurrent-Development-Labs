# Dining Philosophers

Five philosophers think and eat using five shared forks. A philosopher needs
both neighbouring forks to eat. At most four philosophers may try to pick up
forks at the same time, preventing a circular wait. Each eats three times,
so the program can finish.

## Run

From this directory, run `go run .`. Each philosopher should print three
`is eating` messages. The order may vary.

The program uses the Go standard library and requires Go 1.23 or newer.
Run the tests with `go test`.

## Files

- `main.go`: philosophers, forks and the four-seat limit.
- `main_test.go`: checks that every philosopher eats three times.
- `go.mod`: Go module and version.

## To Do

- No known errors.

## Author

Runge Wang (C00304516)

## Documentation

Code documentation: see [DOCS.md](DOCS.md).

## Source and license

Based on Dr Joseph Kehoe's Dining Philosophers Go template (21 October 2024)
and modified by Runge Wang (C00304516). Like the other lab templates, this lab
uses the GNU General Public License version 3 or later. See the
[GPLv3 text](../Barrier/COPYING.GPLv3).

## GitHub

[Dining Philosophers lab folder](https://github.com/rungewang7-blip/Concurrent-Development-Labs/tree/main/DiningPhilosophers)
