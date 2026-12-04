# Dining Philosophers: Code Documentation

## Design

Each fork is a channel with room for one token, so only one philosopher can hold it. A philosopher needs both neighbouring forks to eat. Deadlock could happen if all five picked up their left fork at once, so a `room` channel with room for four tokens lets at most four philosophers try at the same time. At least one of them can then get both forks, eat and put them down, so the program always finishes.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

```text
package main // import "diningphilosophers"

Package main is the Dining Philosophers lab: at most four philosophers may reach
for forks at once, so a deadlock cannot happen.

CONSTANTS

const philCount = 5
    philCount is the number of philosophers and forks.

const rounds = 3
    rounds is how many times each philosopher eats.


FUNCTIONS

func doPhilStuff(index int, wg *sync.WaitGroup, forks map[int]chan bool, room chan bool)
    doPhilStuff is one philosopher: think, enter the room, eat, leave.

func eat(index int)
    eat prints that a philosopher is eating.

func getForks(index int, forks map[int]chan bool)
    getForks picks up the left fork, then the right fork.

func main()
    main makes the forks and the room, then starts the philosophers.

func putForks(index int, forks map[int]chan bool)
    putForks puts down both forks.

func think(index int)
    think prints that a philosopher is thinking.

```

