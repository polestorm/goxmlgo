# xmlreader

A streaming XML 1.0 reader with namespaces, in pure Go, written from the W3C recommendations (XML 1.0 Fifth
Edition, Namespaces in XML 1.0 Third Edition). No dependencies outside the standard library.

```go
import "github.com/polestorm/goxmlgo/xmlreader"

r := xmlreader.New(f, xmlreader.Options{}) // default limits, namespaces on
for {
	t, err := r.Next() // io.EOF at the end; *xmlreader.Error with Code, Line, Column
	if err != nil {
		break
	}
	if t.Kind == xmlreader.KindStartElement {
		fmt.Println(t.Line, t.Column, t.Name.Space, t.Name.Local, len(t.Attrs))
	}
}
```

Beyond `Next`:

- `Skip` passes over the rest of an element without building its tokens; the content is still checked;
- `Reset` reads the next document with the same Reader and its buffers (many small documents);
- `Token.Namespaces` and `NamespaceScope` give the namespace declarations and the namespaces in scope to code that
  sees only tokens; `TokenReader` is the interface of such a stream;
- `Declaration` returns the XML declaration and the encoding of the input;
- `Limits.MaxElements` bounds the number of elements, for callers that build something for each;
- `Notations`, `UnparsedEntity` and `UnparsedEntityURI` give what the internal subset declares: the notations,
  and for an unparsed entity its system and public identifiers as written (nothing is read from them).

The slices of a token (`Attrs`, `Namespaces`, `Data`) are valid until the next `Next` or `Skip`; its strings may
be kept.

The package was first published as `goxsdgo/xmlreader`; v0.1.0 here has the same API and the same behaviour as
goxsdgo v0.3.0 ([how that was checked](../docs/provenance.md)). From v0.2.0 the API only grows. Error codes are
listed in [docs/errors.md](../docs/errors.md), deliberate differences from the test suite and from encoding/xml in
[docs/differences.md](../docs/differences.md).

## Compared with encoding/xml

Measured on 2026-11-26; every number leads to its input, method and raw result through the footnotes.

| | xmlreader | encoding/xml |
|---|---|---|
| W3C XML Conformance, in-scope cases[^conf] | **1725 / 1727** | 1146 / 1727 |
| … malformed documents rejected | **951 / 951** | 434 / 951 |
| … well-formed documents read | **774 / 776** | 712 / 776 |
| Speed, 8.8 MB JPK-like document[^perf] | **247 MB/s** | 89 MB/s (`Token`), 98 MB/s (`RawToken`) |
| Memory allocated reading it[^perf] | **150 KB, 70 allocations** | 46 MB, 1.26 M allocations (`Token`) |
| Position | **line and column of every token and error**; end of each start tag | `InputPos` after a token; line in error text |
| Errors | **fixed code** (`wfc-unique-att-spec`, …), line, column, message | message text only |
| Internal DTD subset | **internal entities, attribute defaults and types, notations** | returned as raw text |
| External entities, network | never read | never read |
| Limits (depth, names, attributes, text, entity expansion) | **on by default** | none built in |
| Encodings | UTF-8, UTF-16, ISO-8859-1, US-ASCII | UTF-8; others through `CharsetReader` |
| Tokens | not copied, valid until the next `Next` | new values for every token |
| Decoding into structs (`Unmarshal`), writing XML (`Encoder`) | no | **yes** |
| XML 1.1 | no | no |

Some documents the two readers treat differently:

| Document | xmlreader | encoding/xml |
|---|---|---|
| `<a x='1' x='2'/>` | `1:10: wfc-unique-att-spec` | accepted, both attributes returned |
| `<a/><b/>` | `1:5: xml-content-outside-root` | accepted, two root elements |
| `<p:a/>` | `1:1: nsc-prefix-declared` | accepted |
| `<!DOCTYPE a [<!ENTITY e "v">]><a>&e;</a>` | read, text `v` | rejected: the entity is not known |
| `<a>]]></a>` | `1:4: xml-cdata-end` | rejected |
| `<a>&undefined;</a>` | `1:4: wfc-entity-declared` | rejected |

Use encoding/xml when you need `Unmarshal`, `Marshal` or a writer, and the input comes from a trusted source.
Use xmlreader when you need to know that a document is well-formed, where an error is, or when you read large or
untrusted input.

[^conf]: The cases of the W3C XML Conformance Test Suite 20130923 that apply to XML 1.0 Fifth Edition and
    Namespaces 1.0 without external entities; the same cases for both readers. A well-formed case passes when the
    document is read without an error (xmlreader must also give the canonical form, where the suite has one), a
    malformed case when it is rejected. Per-case results:
    [docs/results/xmlreader-conformance.tsv](../docs/results/xmlreader-conformance.tsv); how to fetch the suite
    and repeat the run: [docs/methodology.md](../docs/methodology.md#reader-against-encodingxml); the cases out of
    scope and the two failures: [docs/differences.md](../docs/differences.md).
[^perf]: Median of 5 runs of `go test -bench` on an Apple M4, one goroutine; a deterministic JPK-like document of
    20,000 rows generated in memory (`jpkLike` in `reader_test.go`). Raw output:
    [docs/results/xmlreader-bench.txt](../docs/results/xmlreader-bench.txt); method, commands and known limits:
    [docs/methodology.md](../docs/methodology.md#reader-against-encodingxml).
