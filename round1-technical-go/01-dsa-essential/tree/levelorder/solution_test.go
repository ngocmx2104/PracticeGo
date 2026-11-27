package levelorder

import (
	"reflect"
	"testing"
)

func TestLevelOrder(t *testing.T) {
	root := &TreeNode{Val: 3,
		Left: &TreeNode{Val: 9},
		Right: &TreeNode{Val: 20,
			Left:  &TreeNode{Val: 15},
			Right: &TreeNode{Val: 7},
		},
	}
	want := [][]int{{3}, {9, 20}, {15, 7}}
	if got := LevelOrder(root); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := LevelOrder(nil); got != nil {
		t.Fatalf("nil tree = %v, want nil", got)
	}
	single := LevelOrder(&TreeNode{Val: 1})
	if !reflect.DeepEqual(single, [][]int{{1}}) {
		t.Fatalf("single = %v", single)
	}
}
