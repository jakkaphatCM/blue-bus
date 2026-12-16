package apperror

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite docs/error-codes.json")

const codesFile = "../../docs/error-codes.json"

type codeInventory struct {
	Errors []string `json:"errors"`
	Fields []string `json:"fields"`
}

// extraFieldCodes are field codes the scan cannot see because the code is
// not a literal at the FieldError: hold.implem.go withField copies a
// sentinel's Code into the field (TRIP_NOT_FOUND, TRIP_NOT_BOOKABLE) and
// payment.implem.go sets Code: e.Code (BOOKING_NOT_PAYABLE). Keep this list
// in step with those call sites.
var extraFieldCodes = []string{"TRIP_NOT_FOUND", "TRIP_NOT_BOOKABLE", "BOOKING_NOT_PAYABLE"}

// scanCodes inventories every API error code and field error code in the
// module's non-test Go files, for the frontends' message tests.
func scanCodes(t *testing.T, root string) codeInventory {
	t.Helper()
	errs := map[string]bool{"VALIDATION_FAILED": true, "RATE_LIMITED": true, "INTERNAL_SERVER_ERROR": true}
	fields := map[string]bool{}
	for _, c := range extraFieldCodes {
		fields[c] = true
	}
	lit := func(e ast.Expr) (string, bool) {
		b, ok := e.(*ast.BasicLit)
		if !ok || b.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(b.Value)
		return s, err == nil
	}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			n := d.Name()
			if path != root && (strings.HasPrefix(n, ".") || n == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		isResponse := strings.HasSuffix(filepath.ToSlash(path), "internal/engine/response.go")
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				isNew := false
				switch fn := x.Fun.(type) {
				case *ast.Ident:
					isNew = fn.Name == "New" && f.Name.Name == "apperror"
				case *ast.SelectorExpr:
					p, ok := fn.X.(*ast.Ident)
					isNew = ok && p.Name == "apperror" && fn.Sel.Name == "New"
				}
				if isNew && len(x.Args) == 2 {
					if s, ok := lit(x.Args[1]); ok {
						errs[s] = true
					}
				}
			case *ast.CompositeLit:
				var name string
				switch ty := x.Type.(type) {
				case *ast.Ident:
					name = ty.Name
				case *ast.SelectorExpr:
					name = ty.Sel.Name
				}
				if x.Type == nil {
					// Elided element type, as in []FieldError{{Field: ..., Code: ...}}.
					var hasField, hasCode bool
					for _, el := range x.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							if k, ok := kv.Key.(*ast.Ident); ok {
								hasField = hasField || k.Name == "Field"
								hasCode = hasCode || k.Name == "Code"
							}
						}
					}
					if hasField && hasCode {
						name = "FieldError"
					}
				}
				if name != "FieldError" && name != "AppError" {
					return true
				}
				for _, el := range x.Elts {
					kv, ok := el.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					if k, ok := kv.Key.(*ast.Ident); !ok || k.Name != "Code" {
						continue
					}
					if s, ok := lit(kv.Value); ok {
						if name == "AppError" {
							errs[s] = true
						} else if !isResponse {
							fields[s] = true
						}
					}
				}
			case *ast.ValueSpec:
				if !isResponse {
					return true
				}
				for i, nm := range x.Names {
					if strings.HasPrefix(nm.Name, "Err") && i < len(x.Values) {
						if s, ok := lit(x.Values[i]); ok {
							errs[s] = true
						}
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	keys := func(m map[string]bool) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	return codeInventory{Errors: keys(errs), Fields: keys(fields)}
}

func TestErrorCodesFile(t *testing.T) {
	got := scanCodes(t, "../..")
	want, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if *update {
		if err := os.MkdirAll(filepath.Dir(codesFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(codesFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(codesFile)
	if err != nil {
		t.Fatalf("read %s: %v (run go test ./shared/apperror -run TestErrorCodesFile -update)", codesFile, err)
	}
	if string(have) != string(want) {
		t.Fatalf("docs/error-codes.json is stale; run go test ./shared/apperror -run TestErrorCodesFile -update\nwant:\n%s\nhave:\n%s", want, have)
	}
}
