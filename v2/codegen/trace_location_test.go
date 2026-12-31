package codegen

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/dave/jennifer/jen"
)

func TestTraceLocation(t *testing.T) {
	// Renumber all the nodes and change the emission order between packages.
	// Generated service files must stay identical and resolve the new IDs.
	a, b := &File{pkgPath: "example.com/a"}, &File{pkgPath: "example.com/b"}
	for _, offset := range []uint32{0, 100} {
		g := new(Generator)
		if got, want := fmt.Sprintf("%#v", g.TraceLocation(a, 0)), fmt.Sprintf("%#v", jen.Lit(uint32(0))); got != want || g.TraceLocations != nil {
			t.Fatalf("absent location: got %s with table %v", got, g.TraceLocations)
		}
		check := func(f *File, id uint32, slot int) {
			t.Helper()
			got := fmt.Sprintf("%#v", g.TraceLocation(f, id+offset))
			want := fmt.Sprintf("appconf.Static.TraceLocations[%q][%d]", f.pkgPath, slot)
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		}
		if offset != 0 {
			check(b, 3, 0)
		}
		check(a, 1, 0)
		if offset == 0 {
			check(b, 3, 0)
		}
		check(a, 2, 1)
		want := map[string][]uint32{"example.com/a": {offset + 1, offset + 2}, "example.com/b": {offset + 3}}
		if !reflect.DeepEqual(g.TraceLocations, want) {
			t.Fatalf("table %v, want %v", g.TraceLocations, want)
		}
	}
}
