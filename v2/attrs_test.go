package btclog

import (
	"context"
	"reflect"
	"testing"
)

func TestWithCtxDoesNotAliasParentSlice(t *testing.T) {
	base := WithCtx(context.Background(), "a", 1)
	base = WithCtx(base, "b", 2)
	base = WithCtx(base, "c", 3)

	child1 := WithCtx(base, "child", "one")
	child2 := WithCtx(base, "child", "two")

	got1 := mergeAttrs(child1, nil)
	got2 := mergeAttrs(child2, nil)

	want1 := []any{"a", 1, "b", 2, "c", 3, "child", "one"}
	want2 := []any{"a", 1, "b", 2, "c", 3, "child", "two"}

	if !reflect.DeepEqual(got1, want1) {
		t.Fatalf("child1 attrs corrupted by sibling WithCtx: got %v, want %v", got1, want1)
	}
	if !reflect.DeepEqual(got2, want2) {
		t.Fatalf("child2 attrs mismatch: got %v, want %v", got2, want2)
	}
}
