package avltree_int

import "testing"

func TestElement_InsertValue_simple(t *testing.T) {
	root := Empty()
	root.InsertValue(100)
	root.InsertValue(50)
	root.InsertValue(150)
	root.InsertValue(25)

	// Die ersten 4 Werte sollten genau wie beim "normalen" binären Suchbaum
	// eingefügt werden, da die Balance noch nicht verletzt ist.
	// Erwarteter Baum:
	//         100
	//        /   \
	//      50    150
	//     /
	//   25

	if v := root.Value(); v != 100 {
		t.Errorf("Expected root value to be %d, got %d", 100, v)
	}
	if v := root.Left().Value(); v != 50 {
		t.Errorf("Expected value at path 'L' to be %d, got %d", 50, v)
	}
	if v := root.Right().Value(); v != 150 {
		t.Errorf("Expected value at path 'R' to be %d, got %d", 150, v)
	}
	if v := root.Left().Left().Value(); v != 25 {
		t.Errorf("Expected value at path 'LL' to be %d, got %d", 25, v)
	}
}

func TestElement_InsertValue_rotation(t *testing.T) {
	root := Empty()
	root.InsertValue(100)
	root.InsertValue(50)
	root.InsertValue(150)
	root.InsertValue(25)
	root.InsertValue(12)

	// Das Einfügen von 12 sollte eine Rotation auslösen, da der linke Teilbaum von 'L' zu tief wird.
	// Erwarteter Baum nach Rotation:
	//         100
	//        /   \
	//      25    150
	//     /  \
	//   12   50

	if v := root.Value(); v != 100 {
		t.Errorf("Expected root value to be %d, got %d", 100, v)
	}
	if v := root.Left().Value(); v != 25 {
		t.Errorf("Expected value at path 'L' to be %d, got %d", 25, v)
	}
	if v := root.Right().Value(); v != 150 {
		t.Errorf("Expected value at path 'R' to be %d, got %d", 150, v)
	}
	if v := root.Left().Left().Value(); v != 12 {
		t.Errorf("Expected value at path 'LL' to be %d, got %d", 12, v)
	}
	if v := root.Left().Right().Value(); v != 50 {
		t.Errorf("Expected value at path 'LR' to be %d, got %d", 50, v)
	}
}
