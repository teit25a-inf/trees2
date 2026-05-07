package avltree_int

// BalanceFactor berechnet den Balance-Faktor des Elements.
func BalanceFactor(e *Element) int {
	// Hinweis:
	// Berechnen Sie die Höhe des rechten und linken Kindes und geben Sie die Differenz zurück.
	// Ein positiver Wert bedeutet, dass der rechte Teilbaum höher ist.
	// Beachten Sie auch leere Elemente und Blätter.

	// begin:solution
	if e.IsEmpty() {
		return 0
	}

	return e.Right().Height() - e.Left().Height()
	// end:solution
}
