package tree_sitter_swift

// #cgo CFLAGS: -I${SRCDIR}/../../src -std=c11 -fPIC -Wno-macro-redefined
// #include "../../src/parser.c"
// #include "../../src/scanner.c"
import "C"

import "unsafe"

// Language returns the tree-sitter Language for Swift.
func Language() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_swift())
}
