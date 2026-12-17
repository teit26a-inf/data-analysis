package main

func Example_printDiceStatistics() {
	printDiceStatistics([]int{3, 5, 4, 3, 6, 2, 3})

	// Output:
	// Statistik für 7 Würfelwürfe:
	// Wert   Abs.   Rel.  Vert.
	//    2      1   0.14   0.14
	//    3      3   0.43   0.57
	//    4      1   0.14   0.71
	//    5      1   0.14   0.86
	//    6      1   0.14   1.00
	//
	// Histogramm für 7 Würfelwürfe:
	// 2: |*
	// 3: |***
	// 4: |*
	// 5: |*
	// 6: |*
}
