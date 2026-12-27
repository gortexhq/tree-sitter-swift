# tree-sitter-swift

[alex-pinkus/tree-sitter-swift](https://github.com/alex-pinkus/tree-sitter-swift)
(MIT, see `LICENSE`), packaged for Go and used by
[Gortex](https://github.com/zzet/gortex).

Upstream release: 0.7.6, taken from the tag `0.7.6-with-generated-files`
(commit `e7b65eeb55258f819729afed53c48e3075c0b21d`, 2026-12-27). Upstream does
not commit `parser.c` on its main branch.

## What is from upstream

`LICENSE`, and `src/` copied unchanged: `parser.c`, `scanner.c`,
`tree_sitter/*.h`.

## What is ours

`go.mod`, `bindings/go/binding.go` and this file.

## Refresh

```sh
git clone https://github.com/alex-pinkus/tree-sitter-swift upstream
git -C upstream checkout <version>-with-generated-files
cp upstream/src/parser.c upstream/src/scanner.c src/
cp upstream/src/tree_sitter/*.h src/tree_sitter/
cp upstream/LICENSE .
```

Read the `scanner.c` changes, put the new release and commit in this file, and
test with Gortex through a local `replace` before tagging.
