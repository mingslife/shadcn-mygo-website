package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractOmitsUnrelatedGroupedState(t *testing.T) {
	dir := t.TempDir()
	src := `package fixture
var wanted, unwanted = 1, 2
func First() { println(wanted) }
`
	if err := os.WriteFile(filepath.Join(dir, "entry.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := loadPackage(packageInfo{Dir: dir, ImportPath: "fixture", GoFiles: []string{"entry.go"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.extract(entry{Function: "First"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "unwanted") {
		t.Fatalf("unrelated state leaked into example:\n%s", got)
	}
	if err := verifyGenerated("../..", map[string]string{"fixture/first": got}); err != nil {
		t.Fatal(err)
	}
}
