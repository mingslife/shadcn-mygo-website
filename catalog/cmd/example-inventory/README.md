# Example source extraction

Run from `catalog/`:

```sh
go test ./cmd/example-inventory
go run ./cmd/example-inventory -generate -out example-sources.json
```

From the website root, `pnpm build:examples` regenerates the source used by
the selected documentation pages. Run it after changing a catalog demo; the
production build runs it automatically.

The generator loads the 29 target packages with the current Go build settings,
follows `go/types` references across files, recursively flattens referenced
catalog packages using unique prefixes, retains registration wrappers, and
checks that no catalog imports remain. It compiles each output as a separate
Go package before writing the JSON map. The normal command fails without
changing the output file if any demo cannot be extracted or compiled.
`-partial` explicitly allows unsupported entries to be skipped and reports
their IDs on stderr:

```sh
go run ./cmd/example-inventory -generate -partial -out example-sources.partial.json
```

The output is a library package, with `ExampleView` as the entry point; it is
not a self-running application. Runtime dependencies outside the catalog are
still required. The compile check runs with the current platform and build
tags, not every possible Go target.

Limitations:

* Single-file `//go:embed` into `string` or `[]byte` is inlined; patterns,
  multiple files and `embed.FS` are rejected. Inlined binary data can make the
  JSON and displayed source large.
* Every method of a selected local named type is retained, including methods
  needed implicitly by interfaces; this is conservative, not a minimal method
  set.
* A non-registration `init` that directly or through same-package declarations
  references a selected package object is retained with its dependencies.
  When a selected dependency's `init` would
  precede another selected package's initialized variables, flattening rejects
  the example: a single Go package cannot preserve that ordering directly.
  Initialization side effects through external calls or unrelated state cannot
  be inferred reliably; compile validation does not establish runtime equivalence.
* Embedded catalog types, dot or side-effect-only catalog imports, and catalog
  references in registration wrappers are rejected when flattening cannot
  preserve their semantics. A non-registration `init` that references another
  catalog package is also rejected during flattening. Existing wrappers without
  catalog references work.
* Const groups remain intact for `iota` and implicit expressions; multi-name
  variable declarations remain intact. Distinct files using the same import
  alias for different packages are rejected.
* The registration parser expects the current `register.go` shapes. Its
  runtime-registry test catches missing or additional registered IDs, but a
  changed wrapper or side-effect pattern still requires review.
