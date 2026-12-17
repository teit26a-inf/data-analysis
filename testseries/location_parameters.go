package testseries

// Diese Aufgaben berechnen Lageparameter einer Testreihe:
// Kennwerte, die angeben, wo die Werte ungefähr liegen,
// z. B. den Durchschnitt oder den Median.

// Average erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert den Durchschnittswert.
// Ist die Liste leer, wird `0.0` zurückgegeben.
//
// TODO
func Average(values []int) float64 {
	if len(values) == 0 {
		return 0.0
	}

	return 0.0
}

// Median erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert den Median: den Wert in der Mitte der sortierten
// Liste. Hat die Liste eine gerade Anzahl von Elementen, ist es der
// Durchschnitt der beiden mittleren Werte, ohne Nachkommastellen.
// Ist die Liste leer, wird `0` zurückgegeben.
//
// TODO
func Median(values []int) int {
	if len(values) == 0 {
		return 0
	}
	sorted := make([]int, len(values))
	copy(sorted, values)

	return sorted[len(sorted)/2]
}

// Mode erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert den Modus: den Wert, der am häufigsten in der Liste
// vorkommt. Falls mehrere Werte am häufigsten vorkommen, wird der kleinste
// dieser Werte zurückgegeben. Ist die Liste leer, wird `0` zurückgegeben.
//
// TODO
func Mode(values []int) int {
	if len(values) == 0 {
		return 0
	}
	mode := 0

	return mode
}

// GeometricMean erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert das geometrische Mittel: die `n`-te Wurzel
// aus dem Produkt der `n` Werte.
// Ist die Liste leer, wird `0.0` zurückgegeben.
//
// TODO
func GeometricMean(values []int) float64 {
	if len(values) == 0 {
		return 0.0
	}

	return 0.0
}

// HarmonicMean erwartet eine Liste mit ganzen Zahlen.
// Die Funktion liefert das harmonische Mittel: den Kehrwert
// des Durchschnitts der Kehrwerte der `n` Werte.
// Ist die Liste leer, wird `0.0` zurückgegeben.
//
// TODO
func HarmonicMean(values []int) float64 {
	if len(values) == 0 {
		return 0.0
	}

	return 0.0
}
