package xmlreader

import (
	"io"
	"strings"
	"testing"
)

// readToEnd czyta dokument do końca i zwraca czytnik, żeby test mógł pytać o deklaracje z DTD.
func readToEnd(t *testing.T, doc string) *Reader {
	t.Helper()
	r := New(strings.NewReader(doc), Options{})
	for {
		_, err := r.Next()
		if err == io.EOF {
			return r
		}
		if err != nil {
			t.Fatalf("%q: %v", doc, err)
		}
	}
}

// TestUnparsedEntityURI: identyfikatory systemowy i publiczny ogólnej encji nieparsowanej (zewnętrznej z NDATA)
// w postaci z deklaracji; każda inna encja i nazwa nieznana dają ok=false; obowiązuje pierwsza deklaracja.
// REQ: XML-032
func TestUnparsedEntityURI(t *testing.T) {
	doc := `<!DOCTYPE doc [
<!NOTATION gif SYSTEM "image/gif">
<!ENTITY pubsys PUBLIC "-//Example//ENTITIES Logo//EN" "img/logo.gif" NDATA gif>
<!ENTITY sys SYSTEM '../a b/photo.gif?x=1&#38;y=2#frag' NDATA gif>
<!ENTITY empty SYSTEM "" NDATA gif>
<!ENTITY extparsed SYSTEM "chapter.xml">
<!ENTITY extparsedpub PUBLIC "-//Example//TEXT Chapter//EN" "chapter.xml">
<!ENTITY internal "text">
<!ENTITY twice SYSTEM "first.gif" NDATA gif>
<!ENTITY twice PUBLIC "-//Example//ENTITIES Second//EN" "second.gif" NDATA gif>
<!ENTITY parsedfirst "text">
<!ENTITY parsedfirst SYSTEM "later.gif" NDATA gif>
<!ENTITY unparsedfirst SYSTEM "kept.gif" NDATA gif>
<!ENTITY unparsedfirst "text">
<!ENTITY % param SYSTEM "param.dtd">
<!ENTITY % sys SYSTEM "other.dtd">
]>
<doc/>`
	r := readToEnd(t, doc)
	cases := []struct {
		name     string
		sys, pub string
		ok       bool
	}{
		{"pubsys", "img/logo.gif", "-//Example//ENTITIES Logo//EN", true},
		// identyfikator systemowy nie jest rozwijany ani zmieniany: odwołania znakowe w nim nie są rozpoznawane (4.2.2)
		{"sys", "../a b/photo.gif?x=1&#38;y=2#frag", "", true},
		{"empty", "", "", true},
		{"extparsed", "", "", false},
		{"extparsedpub", "", "", false},
		{"internal", "", "", false},
		{"twice", "first.gif", "", true},
		{"parsedfirst", "", "", false},
		{"unparsedfirst", "kept.gif", "", true},
		{"param", "", "", false},
		{"unknown", "", "", false},
		{"", "", "", false},
	}
	for _, c := range cases {
		sys, pub, ok := r.UnparsedEntityURI(c.name)
		if sys != c.sys || pub != c.pub || ok != c.ok {
			t.Errorf("UnparsedEntityURI(%q) = %q, %q, %v; want %q, %q, %v", c.name, sys, pub, ok, c.sys, c.pub, c.ok)
		}
		if got := r.UnparsedEntity(c.name); got != c.ok {
			t.Errorf("UnparsedEntity(%q) = %v, UnparsedEntityURI says %v", c.name, got, c.ok)
		}
	}
}

// TestUnparsedEntityURIWhenKnown: deklaracje są znane od tokenu deklaracji typu dokumentu, nie wcześniej;
// dokument bez DTD nie ma żadnej; Reset usuwa deklaracje poprzedniego dokumentu.
// REQ: XML-032
func TestUnparsedEntityURIWhenKnown(t *testing.T) {
	doc := `<!DOCTYPE doc [<!NOTATION n SYSTEM "n"><!ENTITY u SYSTEM "u.bin" NDATA n>]><doc/>`
	r := New(strings.NewReader(doc), Options{})
	if _, _, ok := r.UnparsedEntityURI("u"); ok {
		t.Error("known before the first token")
	}
	tok, err := r.Next()
	if err != nil || tok.Kind != KindDoctype {
		t.Fatalf("first token: %v, %v", tok.Kind, err)
	}
	if sys, pub, ok := r.UnparsedEntityURI("u"); !ok || sys != "u.bin" || pub != "" {
		t.Errorf("after the DOCTYPE token: %q, %q, %v", sys, pub, ok)
	}
	r.Reset(strings.NewReader(`<doc/>`), Options{})
	if _, err := r.Next(); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := r.UnparsedEntityURI("u"); ok {
		t.Error("declaration of the previous document survives Reset")
	}
	var zero Reader
	if _, _, ok := zero.UnparsedEntityURI("u"); ok {
		t.Error("zero Reader knows an entity")
	}
}

// TestUnparsedEntityURIUnreadPE: po odwołaniu do encji parametrycznej, której czytnik nie czyta, dalsze
// deklaracje encji nie są przetwarzane (5.1), chyba że standalone="yes"; tak samo jak w UnparsedEntity.
// REQ: XML-032
func TestUnparsedEntityURIUnreadPE(t *testing.T) {
	subset := ` [
<!NOTATION n SYSTEM "n">
<!ENTITY before SYSTEM "before.bin" NDATA n>
<!ENTITY % ext SYSTEM "ext.dtd">
%ext;
<!ENTITY after SYSTEM "after.bin" NDATA n>
]><doc/>`
	r := readToEnd(t, `<!DOCTYPE doc`+subset)
	if sys, _, ok := r.UnparsedEntityURI("before"); !ok || sys != "before.bin" {
		t.Errorf("before: %q, %v", sys, ok)
	}
	if _, _, ok := r.UnparsedEntityURI("after"); ok {
		t.Error("declaration after an unread parameter entity was processed")
	}
	r = readToEnd(t, `<?xml version="1.0" standalone="yes"?><!DOCTYPE doc`+subset)
	if sys, _, ok := r.UnparsedEntityURI("after"); !ok || sys != "after.bin" {
		t.Errorf("standalone: %q, %v", sys, ok)
	}
}
