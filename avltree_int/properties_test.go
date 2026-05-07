package avltree_int

import "testing"

func TestElement_BalanceFactor(t *testing.T) {
	root := Empty()
	root.InsertValueAt("", 100)
	root.InsertValueAt("L", 50)
	root.InsertValueAt("R", 150)
	root.InsertValueAt("LL", 25)

	if bf := BalanceFactor(root); bf != -1 {
		t.Errorf("Expected balance factor of root to be %d, got %d", -1, bf)
	}
	if bf := BalanceFactor(root.Left()); bf != -1 {
		t.Errorf("Expected balance factor at path 'L' to be %d, got %d", -1, bf)
	}
	if bf := BalanceFactor(root.Right()); bf != 0 {
		t.Errorf("Expected balance factor at path 'R' to be %d, got %d", 0, bf)
	}
	if bf := BalanceFactor(root.Left().Left()); bf != 0 {
		t.Errorf("Expected balance factor at path 'LL' to be %d, got %d", 0, bf)
	}
}
