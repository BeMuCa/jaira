package ticket

import "testing"

// Only a key a caller types has to be a plain name: one a file holds already is
// carried over, or a merge of a hand-written ticket would fail.
func TestACarriedKeyKeepsItsName(t *testing.T) {
	if IsFieldName("a\nb") || IsFieldName(`"approved"`) || !IsFieldName("receipt-send") ||
		!IsFieldName("customer impact") || !IsFieldName("a/b") || !IsFieldName("Gro\u0308\u00dfe") || IsFieldName("a: b") {
		t.Error("IsFieldName")
	}
	d := NewDoc(map[string]string{FieldID: "x"}, nil, "")
	for _, k := range []string{"external ref", "a/b"} {
		if err := d.SetScalar(k, "one"); err != nil {
			t.Errorf("%q: %v", k, err)
		}
	}
}
