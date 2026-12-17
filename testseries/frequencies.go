// Package testseries enthält Funktionen für Testreihen.
// Eine Testreihe ist eine Liste von Messergebnissen, hier ganze Zahlen.
// Die Funktionen bestimmen z. B. absolute und relative Häufigkeiten
// oder Kennwerte wie Median und Mittelwert.
package testseries

// Diese Aufgaben zählen, wie oft jeder Wert in einer Testreihe vorkommt.
// Die Häufigkeiten stehen in einer Liste, die beim kleinsten Wert der
// Testreihe beginnt: An Position `0` steht die Häufigkeit des Minimums,
// an Position `1` die des Werts, der um `1` größer ist, usw.

// AbsoluteFrequencies erwartet eine nicht-leere Liste mit den Werten
// einer ganzzahligen Testreihe. Die Funktion liefert eine Liste mit den
// absoluten Häufigkeiten für jeden Wert zwischen dem Minimum und dem
// Maximum der Testreihe.
//
// TODO
func AbsoluteFrequencies(values []int) []int {
	return []int{}
}

// RelativeFrequencies erwartet eine Liste mit den absoluten Häufigkeiten
// einer ganzzahligen Testreihe. Die Funktion liefert eine Liste mit den
// relativen Häufigkeiten.
//
// TODO
func RelativeFrequencies(absFreqs []int) []float64 {
	freq := make([]float64, len(absFreqs))

	return freq
}
