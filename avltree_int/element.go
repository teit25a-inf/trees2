package avltree_int

import "trees/binsearchtree_int"

// Diese Datei definiert die Element-Struktur für einen AVL-Baum,
// der Integer-Werte speichert. Sie erweitert die grundlegende Element-Struktur
// aus dem bintree_int-Paket um die spezifischen Eigenschaften eines AVL-Baums.
//
// Genauer sind dies die Rotations-Methoden, die nach jedem Einfügen eines
// Werts aufgerufen werden, um die Balance des Baums zu gewährleisten.
type Element struct {
	*binsearchtree_int.Element
}

// Empty erstellt ein neues leeres Element.
func Empty() *Element {
	return &Element{Element: binsearchtree_int.Empty()}
}

// New erstellt ein neues Element mit einem gegebenen Wert.
func New(value int) *Element {
	return &Element{Element: binsearchtree_int.New(value)}
}

// Left gibt das linke Kind des Elements zurück.
func (e *Element) Left() *Element {
	return &Element{Element: e.Element.Left()} // Höhe wird später aktualisiert
}

// Right gibt das rechte Kind des Elements zurück.
func (e *Element) Right() *Element {
	return &Element{Element: e.Element.Right()} // Höhe wird später aktualisiert
}

// SetLeft setzt das linke Kind des Elements auf ein neues Element.
func (e *Element) SetLeft(left *Element) {
	e.Element.SetLeft(left.Element)
}

// SetRight setzt das rechte Kind des Elements auf ein neues Element.
func (e *Element) SetRight(right *Element) {
	e.Element.SetRight(right.Element)
}
