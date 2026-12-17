# Datenanalyse

In dieser Einheit entstehen Funktionen, die für die Analyse von Daten
nützlich sind: Sie bestimmen z. B., wie oft jeder Wert in einer Liste von
Messergebnissen vorkommt, und berechnen Kennwerte wie Mittelwert und Median.
Als Daten dienen simulierte Würfelwürfe.
Außerdem gibt es ein Programm, das fragt, wie oft mit wie vielen Würfeln
gewürfelt werden soll, und die Statistik der Ergebnisse ausgibt.

## Aufbau

- [`intlists`](intlists): Funktionen für Listen von ganzen Zahlen,
  z. B. für den kleinsten Wert oder den Wertebereich einer Liste.
- [`testseries`](testseries): Funktionen für Testreihen.
  Eine Testreihe ist eine Liste von Messergebnissen, hier ganze Zahlen.
  Die Funktionen bestimmen z. B. absolute und relative Häufigkeiten
  oder Kennwerte wie Median und Mittelwert. Sie verwenden die Funktionen
  aus `intlists`.
- [`dice`](dice): Funktionen, die Würfelwürfe simulieren.
  `RollMany` liefert eine Liste von Würfelergebnissen, also eine Testreihe,
  die sich mit `testseries` auswerten lässt.
- [`cmd`](cmd): das Programm, das `dice` und `testseries` verwendet.

## Aufgaben

Für jede Funktion sind Name, Parameter und eine Beschreibung im Kommentar
vorgegeben, die erwarteten Ergebnisse stehen in den Tests.
Zu schreiben ist jeweils der Rumpf der Funktion, der teilweise schon
begonnen ist.
Empfohlene Reihenfolge:

1. [`intlists/intlists.go`](intlists/intlists.go): `Min`, `Max`,
   `ValueRange`, `Sum` und `Product`. Diese Aufgaben brauchen nur Schleifen
   und Listen und eignen sich als Wiederholung der Grundlagen.
2. [`dice/roll.go`](dice/roll.go): `RollSingleDieOnce`,
   `RollMultipleDiceOnce` und `RollMany`. Dafür ist ein kurzer Blick
   in die Dokumentation des Pakets `math/rand` nötig.
3. [`testseries/frequencies.go`](testseries/frequencies.go):
   `AbsoluteFrequencies` und `RelativeFrequencies`.
4. [`testseries/empirical_distribution.go`](testseries/empirical_distribution.go):
   `EmpiricalDistribution` und `Distribution`.
5. [`testseries/location_parameters.go`](testseries/location_parameters.go):
   `Average`, `Median`, `Mode`, `GeometricMean` und `HarmonicMean`.
6. [`testseries/printseries.go`](testseries/printseries.go):
   `PrintDistribution` und `PrintHistogram`.
7. [`cmd/simulator/main.go`](cmd/simulator/main.go): `readUserInput`,
   `printDiceStatistics` und `main`.
   Für `readUserInput` und `main` gibt es keinen Test, weil sie Eingaben lesen.

Die Aufgaben 1 und 2 sind unabhängig voneinander und ein guter Einstieg.
Die Aufgaben in `testseries` verwenden die Funktionen aus `intlists`,
das Programm die aus `dice` und `testseries`.
Die Tests späterer Aufgaben schlagen fehl, bis diese gelöst sind.
Einzelne Tests lassen sich gezielt ausführen,
z. B. mit `go test ./intlists -run ExampleMin`.

## Hinweise

- Die Häufigkeiten einer Testreihe stehen in einer Liste, die beim kleinsten
  Wert der Testreihe beginnt. Für die Testreihe `[12 10 15 12]` sind die
  absoluten Häufigkeiten `[1 0 2 0 0 1]`: An Position `0` steht die
  Häufigkeit der `10`, an Position `1` die der `11` usw.
- Die Würfe sind zufällig, die Ergebnisse also jedes Mal anders.
  Die Tests zu `dice` prüfen deshalb Eigenschaften, die für alle Ergebnisse
  gelten, z. B. dass nach vielen Würfen jede mögliche Augenzahl vorkommt,
  aber keine andere. Genauer ließen sich die Funktionen testen, wenn sie den
  Zufallsgenerator als Parameter bekämen: Ein Test könnte ihnen dann einen
  Generator übergeben, der immer dieselben Zahlen liefert.

## Erweiterungen

Die Aufgaben sind nur ein Anfang: Sie zeigen, wie ein Paket für die
Datenanalyse grundsätzlich aufgebaut sein kann, und bieten einige
Basisfunktionen. Wer weiter üben möchte, kann z. B. Folgendes ergänzen:

- **Weitere Kennwerte:** In `testseries` lassen sich noch viele weitere
  Kennwerte berechnen, z. B. die Varianz, die Standardabweichung, Terzile,
  Quartile oder Quintile.
- **Bessere Histogramme:** `PrintHistogram` gibt für jedes Vorkommen eines
  Werts einen Stern aus. Bei vielen Würfen wird die Ausgabe dann zu breit
  für den Bildschirm. Stattdessen könnte das Histogramm gestaucht werden,
  indem die Anzahl der Sterne durch einen Faktor geteilt wird, sodass die
  Ausgabe immer auf den Bildschirm passt.
- **Daten aus Textdateien:** Statt der Würfelwürfe können die Daten auch
  aus Textdateien gelesen werden, z. B. im CSV-Format. Dafür bietet sich ein
  neues Paket an, dessen Funktionen die Daten als Liste von `int`-Werten
  liefern.
- **Kommazahlen:** Die Funktionen aus `intlists` und `testseries` lassen sich
  auch für `float64`-Werte schreiben. Das verdoppelt zunächst den Code.
  Um das zu vermeiden, helfen _Interfaces_ oder _Generics_.

## Ausführen

Im Verzeichnis dieser Einheit (dort, wo die Datei `go.mod` liegt):

- `go test ./...`: führt alle Tests aus.
- `go run ./cmd/simulator`: fragt, wie oft mit wie vielen Würfeln gewürfelt
  werden soll, und gibt die Statistik aus.
