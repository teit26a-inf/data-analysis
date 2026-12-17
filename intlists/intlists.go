// Package intlists enthält Funktionen für Listen von ganzen Zahlen,
// z. B. für den kleinsten Wert oder den Wertebereich einer Liste.
package intlists

// Diese Aufgaben lassen sich mit Schleifen über Listen lösen
// und wiederholen damit die Grundlagen.
// Das Paket `testseries` verwendet diese Funktionen.

// Min berechnet das Minimum einer Liste von ganzen Zahlen.
// Funktioniert nur für nicht-leere Listen.
//
// TODO
func Min(values []int) int {
	smallest := values[0]

	return smallest
}

// Max berechnet das Maximum einer Liste von ganzen Zahlen.
// Funktioniert nur für nicht-leere Listen.
//
// TODO
func Max(values []int) int {
	largest := values[0]

	return largest
}

// ValueRange erwartet eine nicht-leere Liste mit ganzen Zahlen.
// Die Funktion liefert eine lückenlose Liste mit allen Zahlen zwischen
// dem Minimum und dem Maximum der Liste, z. B. `[2 3 4 5 6 7]`
// für `[7 3 2]`.
//
// TODO
func ValueRange(values []int) []int {
	result := []int{}

	return result
}

// Sum erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert die Summe aller Werte.
//
// TODO
func Sum(values []int) int {
	sum := 0

	return sum
}

// Product erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert das Produkt aller Werte.
//
// TODO
func Product(values []int) int {
	product := 1

	return product
}
