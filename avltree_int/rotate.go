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

	// TODO
	return el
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

	// TODO
	return el
}

// RotateLeftRight führt eine doppelte Rotation (Links-Rechts) um el durch.
// Liefert die neue Wurzel des Teilbaums zurück.
func RotateLeftRight(el *Element) *Element {
	// Hinweis:
	// Eine Links-Rechts-Rotation besteht aus einer Linksrotation am linken Kind,
	// gefolgt von einer Rechtsrotation am aktuellen Element.

	// TODO
	return el
}

// RotateRightLeft führt eine doppelte Rotation (Rechts-Links) um el durch.
// Liefert die neue Wurzel des Teilbaums zurück.
func RotateRightLeft(el *Element) *Element {
	// Hinweis:
	// Eine Rechts-Links-Rotation besteht aus einer Rechtsrotation am rechten Kind,
	// gefolgt von einer Linksrotation am aktuellen Element.

	// TODO
	return el
}
