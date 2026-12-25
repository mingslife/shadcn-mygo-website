package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFlattenMultiLevelInitAndEmbed(t *testing.T) {
	root := "../.."
	dir, err := os.MkdirTemp(root, "example-flatten-fixture-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	base := filepath.Base(dir)
	prefix := catalogPath + "/" + base
	files := map[string]string{
		"a/a.go": fmt.Sprintf(`package a
import %q
var Result int
func First() { Result = b.Value() }
`, prefix+"/b"),
		"b/b.go": fmt.Sprintf(`package b
import %q
func Value() int { return c.Value() }
`, prefix+"/c"),
		"c/c.go": `package c
import _ "embed"
//go:embed data.txt
var data []byte
var state = 0
func init() { setup() }
func setup() { state = 3 }
func Value() int { return state + len(data) }
`,
		"c/data.txt": "abc",
		"unsafe/unsafe.go": fmt.Sprintf(`package unsafeexample
import %q
var Result = b.Value()
func First() { _ = Result }
`, prefix+"/b"),
		"unsafeinit/unsafeinit.go": fmt.Sprintf(`package unsafeinit
import %q
func init() { helper() }
func helper() { _ = b.Value() }
func First() { _ = b.Value() }
`, prefix+"/b"),
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "list", "-deps", "-export", "-json", "./"+base+"/a", "./"+base+"/unsafe", "./"+base+"/unsafeinit")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v: %s", err, commandStderr(err))
	}
	packages := map[string]packageInfo{}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var info packageInfo
		if err := dec.Decode(&info); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		packages[info.ImportPath] = info
	}
	rootPkg, err := loadPackage(packages[prefix+"/a"], packages)
	if err != nil {
		t.Fatal(err)
	}
	got, err := flatten(rootPkg, entry{Function: "First"}, packages)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, catalogPath+"/") || !strings.Contains(got, packagePrefix(prefix+"/b")) ||
		!strings.Contains(got, packagePrefix(prefix+"/c")) || !strings.Contains(got, "func init()") {
		t.Fatalf("flattened source omitted dependency or init, or retained catalog import:\n%s", got)
	}
	verifyDir := filepath.Join(dir, "verify")
	if err := os.Mkdir(verifyDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(verifyDir, "example.go"), []byte(got), 0600); err != nil {
		t.Fatal(err)
	}
	test := `package example
import "testing"
func TestGenerated(t *testing.T) {
	ExampleView()
	if Result != 6 { t.Fatalf("got %d, want 6", Result) }
}
`
	if err := os.WriteFile(filepath.Join(verifyDir, "example_test.go"), []byte(test), 0600); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("go", "test", "./"+base+"/verify")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("runtime check: %v\n%s", err, out)
	}
	unsafePkg, err := loadPackage(packages[prefix+"/unsafe"], packages)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := flatten(unsafePkg, entry{Function: "First"}, packages); err == nil || !strings.Contains(err.Error(), "init order") {
		t.Fatalf("unsafe cross-package initialization must be rejected, got: %v", err)
	}
	unsafeInit, err := loadPackage(packages[prefix+"/unsafeinit"], packages)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := flatten(unsafeInit, entry{Function: "First"}, packages); err == nil || !strings.Contains(err.Error(), "initialization effects") {
		t.Fatalf("catalog calls through init helpers must be rejected, got: %v", err)
	}
}
