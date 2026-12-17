package testseries

// Die empirische Verteilungsfunktion gibt für jeden Wert an, welcher Anteil
// der Testreihe höchstens so groß ist wie dieser Wert. Sie ergibt sich,
// indem die relativen Häufigkeiten der Reihe nach aufsummiert werden.

// EmpiricalDistribution erwartet eine Liste mit den relativen Häufigkeiten
// einer Testreihe. Die Funktion liefert eine Liste, in der für jeden Wert
// der entsprechende Wert der empirischen Verteilungsfunktion steht.
//
// TODO
func EmpiricalDistribution(relativeFreqs []float64) []float64 {
	emp := make([]float64, len(relativeFreqs))

	return emp
}

// Distribution erwartet eine nicht-leere Liste mit ganzzahligen Messwerten.
// Die Funktion liefert eine Liste mit den Werten der empirischen
// Verteilungsfunktion.
//
// TODO
func Distribution(values []int) []float64 {
	return []float64{}
}
