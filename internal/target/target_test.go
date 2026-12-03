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
