# tree-sitter-swift

Fork of [alex-pinkus/tree-sitter-swift](https://github.com/alex-pinkus/tree-sitter-swift) (the
official tree-sitter-recommended Swift grammar) with a regenerated `src/parser.c` committed and Go
bindings under `bindings/go/`. Upstream gitignores `parser.c` and expects consumers to run
`tree-sitter-cli generate`, which doesn't fit Go's module-zip distribution. This fork closes that
gap so `go get github.com/gortexhq/tree-sitter-swift/bindings/go` just works.
