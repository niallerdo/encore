package maingen_test

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"

	"encore.dev/appruntime/exported/config"
	"encr.dev/pkg/option"
	"encr.dev/v2/app"
	"encr.dev/v2/app/legacymeta"
	"encr.dev/v2/codegen"
	"encr.dev/v2/codegen/apigen"
	"encr.dev/v2/internals/testutil"
	"encr.dev/v2/parser"
)

// Removing one endpoint renumbers later endpoints and service initializers.
// Their IDs must follow the metadata, but their generated files should not change.
func TestTraceLocationsSurviveRenumbering(t *testing.T) {
	for _, tests := range []bool{false, true} {
		t.Run("tests="+strconv.FormatBool(tests), func(t *testing.T) {
			c := qt.New(t)
			before, oldIDs := generateBeta(c, tests, "//encore:api private\nfunc Extra(ctx context.Context) error { return nil }\n")
			after, newIDs := generateBeta(c, tests, "")
			c.Assert(newIDs, qt.Not(qt.DeepEquals), oldIDs)
			c.Assert(after, qt.DeepEquals, before)
		})
	}
}

func generateBeta(c *qt.C, tests bool, extra string) (map[string]string, []uint32) {
	tc := testutil.NewContext(c, tests, testutil.ParseTxtar(`
-- go.mod --
module example.com
go 1.20
require encore.dev v1.52.0
-- alpha/alpha.go --
package alpha
import "context"
//encore:api private
func First(ctx context.Context) error { return nil }
`+extra+`
-- beta/beta.go --
package beta
import "context"
//encore:service
type Service struct{}
//encore:api private
func (s *Service) Last(ctx context.Context) error { return nil }
`))
	tc.FailTestOnErrors()
	defer tc.FailTestOnBailout()
	tc.GoModDownload()
	p := parser.NewParser(tc.Context)
	desc := app.ValidateAndDescribe(tc.Context, p.Parse())
	md, nodes := legacymeta.Compute(tc.Errs, desc)
	gen := codegen.New(tc.Context, nodes)
	params := apigen.Params{
		Gen: gen, Desc: desc,
		MainModule:    p.MainModule(),
		RuntimeModule: p.RuntimeModule(),
	}
	if tests {
		params.Test = option.Some(codegen.TestConfig{})
	}
	encoded, err := config.EncodeStatic(apigen.Process(params))
	c.Assert(err, qt.IsNil)
	ids := config.ParseStatic(encoded).TraceLocations["example.com/beta"]
	var setup, endpoint uint32
	for _, pkg := range md.Pkgs {
		if pkg.RelPath != "beta" {
			continue
		}
		for _, node := range pkg.TraceNodes {
			if node.GetServiceInit() != nil {
				setup = uint32(node.Id)
			}
			if node.GetRpcDef() != nil {
				endpoint = uint32(node.Id)
			}
		}
	}
	c.Assert(setup, qt.Not(qt.Equals), uint32(0))
	c.Assert(endpoint, qt.Not(qt.Equals), uint32(0))
	c.Assert(ids, qt.DeepEquals, []uint32{setup, endpoint})
	files := map[string]string{}
	for _, o := range gen.Overlays() {
		if strings.Contains(filepath.ToSlash(o.Source.ToIO()), "/beta/encore_internal__") {
			files[o.Source.Base()] = string(o.Contents)
		}
	}
	c.Assert(files, qt.HasLen, 2)
	return files, ids
}
