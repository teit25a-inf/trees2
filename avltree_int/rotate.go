package avltree_int

// RotateRight führt eine einfache Rechtsrotation um el durch.
// Liefert die neue Wurzel des Teilbaums zurück.
func RotateRight(el *Element) *Element {
	// Hinweis:
	// Baum vor der Rotation:
	//         a
	//        / \
	//       b   c
	//      / \
	//     d   e
	//
	// Baum nach der Rotation:
	//         b
	//        / \
	//       d   a
	//          / \
	//         e   c

	// begin:solution
	a := el
	b := a.Left()
	e := b.Right()

	a.SetLeft(e)
	b.SetRight(a)
	return b
}

// RotateLeft führt eine einfache Linksrotation um el durch.
// Liefert die neue Wurzel des Teilbaums zurück.
func RotateLeft(el *Element) *Element {
	// Hinweis:
	// Baum vor der Rotation:
	//         a
	//        / \
	//       b   c
	//          / \
	//         d   e
	//
	// Baum nach der Rotation:
	//         c
	//        / \
	//       a   e
	//      / \
	//     b   d

	// begin:solution
	a := el
	c := a.Right()
	d := c.Left()

	a.SetRight(d)
	c.SetLeft(a)
	return c
}

// RotateLeftRight führt eine doppelte Rotation (Links-Rechts) um el durch.
// Liefert die neue Wurzel des Teilbaums zurück.
func RotateLeftRight(el *Element) *Element {
	// Hinweis:
	// Eine Links-Rechts-Rotation besteht aus einer Linksrotation am linken Kind,
	// gefolgt von einer Rechtsrotation am aktuellen Element.

	// begin:solution
	el.SetLeft(RotateLeft(el.Left()))
	return RotateRight(el)
}

// RotateRightLeft führt eine doppelte Rotation (Rechts-Links) um el durch.
// Liefert die neue Wurzel des Teilbaums zurück.
func RotateRightLeft(el *Element) *Element {
	// Hinweis:
	// Eine Rechts-Links-Rotation besteht aus einer Rechtsrotation am rechten Kind,
	// gefolgt von einer Linksrotation am aktuellen Element.

	// begin:solution
	el.SetRight(RotateRight(el.Right()))
	return RotateLeft(el)
}
