package dice

import (
	"fmt"
	"slices"
)

// Die Würfe sind zufällig, die Ergebnisse also jedes Mal anders.
// Die Tests prüfen deshalb Eigenschaften, die für alle Ergebnisse gelten:
// Nach vielen Würfen kommt jede mögliche Augenzahl vor, aber keine andere.
// Dass nach `1000` Würfen eine mögliche Augenzahl fehlt,
// ist so unwahrscheinlich, dass es praktisch nie vorkommt.

func ExampleRollSingleDieOnce() {
	results := []int{}
	for range 1000 {
		results = append(results, RollSingleDieOnce())
	}
	fmt.Println(distinctValues(results))

	// Output:
	// [1 2 3 4 5 6]
}

func ExampleRollMultipleDiceOnce() {
	results := []int{}
	for range 100000 {
		results = append(results, RollMultipleDiceOnce(2))
	}
	fmt.Println(distinctValues(results))
	// Für die Summe `7` gibt es sechs Möglichkeiten (`1` und `6`, `2` und `5`
	// usw.), für die Summe `2` nur eine (`1` und `1`). Die `7` kommt deshalb
	// etwa sechsmal so oft vor wie die `2`, sicher aber mehr als dreimal so oft.
	fmt.Println(count(results, 7) > 3*count(results, 2))
	fmt.Println(RollMultipleDiceOnce(0))

	// Output:
	// [2 3 4 5 6 7 8 9 10 11 12]
	// true
	// 0
}

func ExampleRollMany() {
	results := RollMany(2, 1000)
	fmt.Println(len(results))
	fmt.Println(distinctValues(results))
	fmt.Println(distinctValues(RollMany(1, 1000)))
	fmt.Println(len(RollMany(3, 0)))

	// Output:
	// 1000
	// [2 3 4 5 6 7 8 9 10 11 12]
	// [1 2 3 4 5 6]
	// 0
}

// distinctValues liefert die Werte, die in `results` vorkommen,
// aufsteigend sortiert und jeden Wert nur einmal.
func distinctValues(results []int) []int {
	sorted := slices.Clone(results)
	slices.Sort(sorted)
	return slices.Compact(sorted)
}

// count liefert, wie oft `value` in `results` vorkommt.
func count(results []int, value int) int {
	n := 0
	for _, result := range results {
		if result == value {
			n++
		}
	}
	return n
}
