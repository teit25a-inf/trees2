package avltree_int

// InsertValue fügt einen Wert nach den Regeln eines binären Suchbaums in den Baum ein.
func (e *Element) InsertValue(value int) {
	// Hinweis:
	// Verwenden Sie die InsertValue-Methode rekursiv, um den Wert einzufügen.
	// Bestimmen Sie anschließend die Balance des Baums und führen Sie
	// gegebenenfalls Rotationen durch, um die Balance zu gewährleisten.

	// begin:solution
	if e.IsEmpty() {
		e.SetValue(value)
		return
	}

	if value <= e.Value() {
		e.Left().InsertValue(value)
	} else {
		e.Right().InsertValue(value)
	}

	if BalanceFactor(e.Left()) == -2 {
		if BalanceFactor(e.Left().Left()) == -1 {
			e.SetLeft(RotateRight(e.Left()))
		} else {
			e.SetLeft(RotateLeftRight(e.Left()))
		}
		return
	}

	if BalanceFactor(e.Right()) == 2 {
		if BalanceFactor(e.Right().Right()) == 1 {
			e.SetRight(RotateLeft(e.Right()))
		} else {
			e.SetRight(RotateRightLeft(e.Right()))
		}
		return
	}

	// end:solution
}
