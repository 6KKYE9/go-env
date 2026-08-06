package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseEnv(t *testing.T) {
	p := writeEnvFile(t, "# comment\n\nKEY1=value1\nKEY2=\"value with space\"\nKEY3='single'\n")
	entries, m, err := parseEnv(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("应解析 3 个键值, got %d", len(entries))
	}
	if m["KEY1"] != "value1" || m["KEY2"] != "value with space" || m["KEY3"] != "single" {
		t.Fatalf("值解析错误: %+v", m)
	}
}

func TestSetKeyExistingAndNew(t *testing.T) {
	p := writeEnvFile(t, "A=1\nB=2\n")
	entries, _, err := parseEnv(p)
	if err != nil {
		t.Fatal(err)
	}
	entries, _ = setKey(entries, "A", "10")
	entries, _ = setKey(entries, "C", "3")
	if len(entries) != 3 {
		t.Fatalf("set 后应有 3 个, got %d", len(entries))
	}
	if entries[0].Val != "10" {
		t.Errorf("修改已有键失败: %+v", entries[0])
	}
	if entries[2].Key != "C" {
		t.Errorf("新键应追加末尾: %+v", entries[2])
	}
}

func TestDelKey(t *testing.T) {
	p := writeEnvFile(t, "A=1\nB=2\nC=3\n")
	entries, _, _ := parseEnv(p)
	entries = delKey(entries, "B")
	if len(entries) != 2 || entries[0].Key != "A" || entries[1].Key != "C" {
		t.Fatalf("del 结果异常: %+v", entries)
	}
}

func TestWriteEnvQuoting(t *testing.T) {
	p := writeEnvFile(t, "A=1\n")
	entries, _, _ := parseEnv(p)
	entries, _ = setKey(entries, "MSG", "hello world")
	if err := writeEnv(p, entries); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	s := string(raw)
	if !strings.Contains(s, `MSG="hello world"`) {
		t.Fatalf("含空格的值应加引号, got:\n%s", s)
	}
	if !strings.Contains(s, "A=1") {
		t.Fatalf("普通值不应加引号, got:\n%s", s)
	}
}
