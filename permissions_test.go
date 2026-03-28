package permissions

import (
	"testing"
)

func TestIdenticalPermissions(t *testing.T) {
	if !check("files.read", "files.read") {
		t.Error("Expected permissions to match")
	}
}

func TestWildcardPermission(t *testing.T) {
	if !check("*", "files.read") {
		t.Error("Expected wildcard permission to match")
	}
}

func TestWildcardPermissionAtEnd(t *testing.T) {
	if !check("files.*", "files.read") {
		t.Error("Expected wildcard permission to match")
	}
}

func TestWildcardPermissionInMiddle(t *testing.T) {
	if !check("files.*.read", "files.images.read") {
		t.Error("Expected wildcard permission to match")
	}
}

func TestWildcardShorterActual(t *testing.T) {
	if !check("files.*", "files.images.read") {
		t.Error("Expected wildcard permission to match")
	}
}

func TestMultipleWildcards(t *testing.T) {
	if !check("a.*.b.*.c", "a.x.b.y.c") {
		t.Error("Expected wildcard permission to match")
	}
}

func TestMltipleWildcardShorterActual(t *testing.T) {
	if !check("a.*.b.*", "a.x.b.y.c") {
		t.Error("Expected wildcard permission to match")
	}
}

func TestMismatchedPermissions(t *testing.T) {
	if check("files.write", "files.read") {
		t.Error("Expected permissions to not match")
	}
}

func TestMismatchedWildcardInMiddle(t *testing.T) {
	if check("files.*.write", "files.images.read") {
		t.Error("Expected permissions to not match")
	}
}

func TestMismatchedWildcardShorterActual(t *testing.T) {
	if check("files.*", "files") {
		t.Error("Expected permissions to not match")
	}
}
