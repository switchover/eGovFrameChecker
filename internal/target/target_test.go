package target

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGatherSourceFilesAcrossProjects(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"first/src/main/java/Root.java":  "package com; class Root {}",
		"second/generated/Deep.java":     "/* package bad; */\npackage com.example\n .subexample; class Deep {}",
		"second/com/Other.java":          "package egovframework.com; class Other {}",
		"third/com/Prefix.java":          "package comx.example; class Prefix {}",
		"third/com/Default.java":         "class Default { String s = \"package com;\"; }",
		"third/custom/package-info.java": "@org.example.Info(value = \"package other;\") package com.example;",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	n, err := GatherSourceFiles(root, []string{" com ", "com.example", ""})
	if err != nil || n != 3 {
		t.Fatalf("got %d Java files, error %v; want 3", n, err)
	}
	for fqcn, name := range map[string]string{
		"com.Root":                    "first/src/main/java/Root.java",
		"com.example.subexample.Deep": "second/generated/Deep.java",
		"com.example.package-info":    "third/custom/package-info.java",
	} {
		if got := GetSourceFile(fqcn); got != filepath.Join(root, name) {
			t.Errorf("lookup %s = %q, want %s", fqcn, got, name)
		}
	}

	n, err = GatherSourceFiles(root, []string{"com.example.subexample", "egovframework"})
	if err != nil || n != 2 {
		t.Fatalf("second scan got %d files, error %v; want 2", n, err)
	}
	if GetSourceFile("com.Root") != "" || GetSourceFile("egovframework.com.Other") == "" {
		t.Fatal("second scan did not index the newly selected packages")
	}
}

func TestGatherSourceFilesRejectsEmptyPackages(t *testing.T) {
	if _, err := GatherSourceFiles(t.TempDir(), []string{" ", ""}); err == nil {
		t.Fatal("expected an error for an empty package selection")
	}
}

func TestGatherSourceFilesReadsJavaHeaderSyntax(t *testing.T) {
	tests := []struct {
		name, filename, source, pkg string
	}{
		{"CR comment", "Probe.java", "// header\rpackage com.example; class Probe {}", "com.example"},
		{"CRLF comment", "Probe.java", "// header\r\npackage com.example; class Probe {}", "com.example"},
		{"Unicode identifier", "Probe.java", `package com.\uu0065xample; class Probe {}`, "com.example"},
		{"Unicode comment and line end", "Probe.java", `\u002f\u002f package wrong;\u000dpackage com.example; class Probe {}`, "com.example"},
		{"Ineligible escape inside string", "package-info.java", `@Note("\\u0022 )") package com.example;`, "com.example"},
		{"Escape after translated backslash", "package-info.java", `@Note("\u005c\u0022 )") package com.example;`, "com.example"},
		{"Supplementary identifier", "Probe.java", `package com.\ud801\udc00; class Probe {}`, "com.𐐀"},
		{"Text block in annotation", "package-info.java", "@Note(\"\"\"\n  )\n  package wrong;\n  \\\"\"\"\n  \"\"\")\npackage com.example;", "com.example"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, tt.filename)
			if err := os.WriteFile(path, []byte(tt.source), 0600); err != nil {
				t.Fatal(err)
			}
			n, err := GatherSourceFiles(dir, []string{tt.pkg})
			if err != nil || n != 1 {
				t.Fatalf("got %d Java files, error %v; want 1", n, err)
			}
		})
	}
}
