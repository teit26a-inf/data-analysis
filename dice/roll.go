// Package dice simuliert Würfelwürfe.
package dice

// Diese Aufgaben simulieren Würfelwürfe mit Zufallszahlen
// aus dem Paket `math/rand`.
// `RollMany` liefert eine Liste von Würfelergebnissen. Das ist eine einfache
// Testreihe, die sich mit dem Paket `testseries` auswerten lässt.

// RollSingleDieOnce simuliert einen Wurf mit einem Würfel:
// Die Funktion liefert eine Zufallszahl von `1` bis `6`.
//
// TODO
func RollSingleDieOnce() int {
	return 0
}

// RollMultipleDiceOnce simuliert einen Wurf mit mehreren Würfeln.
// Die Funktion erwartet die Anzahl `d` der Würfel und liefert die Summe
// der Augenzahlen. Ohne Würfel ist die Summe `0`.
//
// TODO
func RollMultipleDiceOnce(d int) int {
	sum := 0

	return sum
}

// RollMany simuliert mehrere Würfe mit einem oder mehreren Würfeln:
// Die Funktion erwartet die Anzahl `d` der Würfel und die Anzahl `n` der Würfe.
// Die Funktion würfelt `n`-mal und liefert eine Liste mit den Ergebnissen.
//
// TODO
func RollMany(d, n int) []int {
	rollResults := make([]int, n)

	return rollResults
}
