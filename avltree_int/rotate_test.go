package avltree_int

import "testing"

func TestElement_RotateRight(t *testing.T) {
	root := Empty()
	root.InsertValueAt("", 100)
	root.InsertValueAt("L", 50)
	root.InsertValueAt("R", 150)
	root.InsertValueAt("LL", 25)
	root.InsertValueAt("LR", 42)

	// Baum vor der Rotation:
	//         100
	//        /   \
	//      50    150
	//     /  \
	//   25   42

	// Baum nach der Rotation:
	//         50
	//        /  \
	//      25    100
	//            /  \
	//          42    150

	newRoot := RotateRight(root)

	if v := newRoot.Value(); v != 50 {
		t.Errorf("Expected new root value to be %d, got %d", 50, v)
	}
	if v := newRoot.Left().Value(); v != 25 {
		t.Errorf("Expected value at path 'L' to be %d, got %d", 25, v)
	}
	if v := newRoot.Right().Value(); v != 100 {
		t.Errorf("Expected value at path 'R' to be %d, got %d", 100, v)
	}
	if v := newRoot.Right().Left().Value(); v != 42 {
		t.Errorf("Expected value at path 'RL' to be %d, got %d", 42, v)
	}
	if v := newRoot.Right().Right().Value(); v != 150 {
		t.Errorf("Expected value at path 'RR' to be %d, got %d", 150, v)
	}
}

func TestElement_RotateLeft(t *testing.T) {
	root := Empty()
	root.InsertValueAt("", 100)
	root.InsertValueAt("L", 50)
	root.InsertValueAt("R", 150)
	root.InsertValueAt("RL", 125)
	root.InsertValueAt("RR", 175)

	// Baum vor der Rotation:
	//         100
	//        /   \
	//      50    150
	//            /  \
	//          125   175

	// Baum nach der Rotation:
	//         150
	//        /   \
	//      100    175
	//     /   \
	//   50    125

	newRoot := RotateLeft(root)

	if v := newRoot.Value(); v != 150 {
		t.Errorf("Expected new root value to be %d, got %d", 150, v)
	}
	if v := newRoot.Left().Value(); v != 100 {
		t.Errorf("Expected value at path 'L' to be %d, got %d", 100, v)
	}
	if v := newRoot.Right().Value(); v != 175 {
		t.Errorf("Expected value at path 'R' to be %d, got %d", 175, v)
	}
	if v := newRoot.Left().Left().Value(); v != 50 {
		t.Errorf("Expected value at path 'LL' to be %d, got %d", 50, v)
	}
	if v := newRoot.Left().Right().Value(); v != 125 {
		t.Errorf("Expected value at path 'LR' to be %d, got %d", 125, v)
	}
}

func TestElement_RotateLeftRight(t *testing.T) {
	root := Empty()
	root.InsertValueAt("", 100)
	root.InsertValueAt("L", 50)
	root.InsertValueAt("R", 150)
	root.InsertValueAt("LL", 25)
	root.InsertValueAt("LR", 42)
	root.InsertValueAt("LRL", 38)

	// Baum vor der Rotation:
	// 	   100
	// 	  /   \
	// 	50    150
	//  /  \
	// 25   42
	//      /
	//     38

	// Baum nach der Rotation:
	// 	   42
	// 	  /  \
	// 	50    100
	//  / \     \
	// 25  38   150

	newRoot := RotateLeftRight(root)

	if v := newRoot.Value(); v != 42 {
		t.Errorf("Expected new root value to be %d, got %d", 42, v)
	}
	if v := newRoot.Left().Value(); v != 50 {
		t.Errorf("Expected value at path 'L' to be %d, got %d", 50, v)
	}
	if v := newRoot.Right().Value(); v != 100 {
		t.Errorf("Expected value at path 'R' to be %d, got %d", 100, v)
	}
	if v := newRoot.Left().Left().Value(); v != 25 {
		t.Errorf("Expected value at path 'LL' to be %d, got %d", 25, v)
	}
	if v := newRoot.Left().Right().Value(); v != 38 {
		t.Errorf("Expected value at path 'LR' to be %d, got %d", 38, v)
	}
	if v := newRoot.Right().Right().Value(); v != 150 {
		t.Errorf("Expected value at path 'RR' to be %d, got %d", 150, v)
	}
}

func TestElement_RotateRightLeft(t *testing.T) {
	root := Empty()
	root.InsertValueAt("", 100)
	root.InsertValueAt("L", 50)
	root.InsertValueAt("R", 150)
	root.InsertValueAt("RL", 125)
	root.InsertValueAt("RR", 175)
	root.InsertValueAt("RLR", 135)

	// Baum vor der Rotation:
	//         100
	//        /   \
	//      50    150
	//            /  \
	//          125   175
	//            \
	//            135

	// Baum nach der Rotation:
	// 	       125
	//        /   \
	//      100   150
	//     /     /   \
	//   50    135   175

	newRoot := RotateRightLeft(root)

	if v := newRoot.Value(); v != 125 {
		t.Errorf("Expected new root value to be %d, got %d", 125, v)
	}
	if v := newRoot.Left().Value(); v != 100 {
		t.Errorf("Expected value at path 'L' to be %d, got %d", 100, v)
	}
	if v := newRoot.Right().Value(); v != 150 {
		t.Errorf("Expected value at path 'R' to be %d, got %d", 150, v)
	}
	if v := newRoot.Left().Left().Value(); v != 50 {
		t.Errorf("Expected value at path 'LL' to be %d, got %d", 50, v)
	}
	if v := newRoot.Right().Left().Value(); v != 135 {
		t.Errorf("Expected value at path 'RL' to be %d, got %d", 135, v)
	}
	if v := newRoot.Right().Right().Value(); v != 175 {
		t.Errorf("Expected value at path 'RR' to be %d, got %d", 175, v)
	}
}
