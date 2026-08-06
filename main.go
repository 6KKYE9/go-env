// go-env 是 .env 文件解析/查看工具（自己解析，不依赖 godotenv）。
// 子命令：
//   show <文件>            解析并列出 KEY=VALUE
//   get  <文件> <KEY>      取某个键的值
//   export <文件>          输出可被 shell `eval`/source 的 export 语句
//   set  <文件> <KEY> <值> 新增或修改一个键并写回（保留其它行与注释）
//   del  <文件> <KEY>      删除一个键并写回
// 支持 # 注释、空行、VALUE 带引号。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// kv 是一对键值，按顺序保存以便写回时保持原顺序。
type kv struct {
	Key string
	Val string
}

func main() {
	if len(os.Args) < 3 {
		usage()
		os.Exit(1)
	}
	cmd, file := os.Args[1], os.Args[2]
	entries, m, err := parseEnv(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开失败:", err)
		os.Exit(1)
	}

	switch cmd {
	case "show":
		for _, e := range entries {
			fmt.Printf("%s=%s\n", e.Key, e.Val)
		}
	case "get":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-env get <文件> <KEY>")
			os.Exit(1)
		}
		fmt.Println(m[os.Args[3]])
	case "export":
		// 按字母序输出，便于 diff
		keys := make([]string, 0, len(entries))
		for _, e := range entries {
			keys = append(keys, e.Key)
		}
		sortStrings(keys)
		for _, k := range keys {
			fmt.Printf("export %s=%q\n", k, m[k])
		}
	case "set":
		if len(os.Args) < 5 {
			fmt.Println("用法: go-env set <文件> <KEY> <值>")
			os.Exit(1)
		}
		entries, err = setKey(entries, os.Args[3], os.Args[4])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := writeEnv(file, entries); err != nil {
			fmt.Fprintln(os.Stderr, "写入失败:", err)
			os.Exit(1)
		}
		fmt.Printf("已设置 %s\n", os.Args[3])
	case "del":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-env del <文件> <KEY>")
			os.Exit(1)
		}
		entries = delKey(entries, os.Args[3])
		if err := writeEnv(file, entries); err != nil {
			fmt.Fprintln(os.Stderr, "写入失败:", err)
			os.Exit(1)
		}
		fmt.Printf("已删除 %s\n", os.Args[3])
	default:
		usage()
		os.Exit(1)
	}
}

// parseEnv 读取 .env 文件，返回有序键值列表与查找表。
func parseEnv(path string) ([]kv, map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	var entries []kv
	m := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		entries = append(entries, kv{key, val})
		m[key] = val
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	return entries, m, nil
}

// setKey 在有序列表中新增或修改键，保持已有顺序；新键追加到末尾。
func setKey(entries []kv, key, val string) ([]kv, error) {
	for i := range entries {
		if entries[i].Key == key {
			entries[i].Val = val
			return entries, nil
		}
	}
	return append(entries, kv{key, val}), nil
}

// delKey 从有序列表中删除指定键。
func delKey(entries []kv, key string) []kv {
	out := entries[:0]
	for _, e := range entries {
		if e.Key != key {
			out = append(out, e)
		}
	}
	return out
}

// writeEnv 把键值写回文件，值含空格或特殊字符时加双引号。
func writeEnv(path string, entries []kv) error {
	var sb strings.Builder
	for _, e := range entries {
		if strings.ContainsAny(e.Val, " #\"'") || e.Val == "" {
			sb.WriteString(fmt.Sprintf("%s=%q\n", e.Key, e.Val))
		} else {
			sb.WriteString(fmt.Sprintf("%s=%s\n", e.Key, e.Val))
		}
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

func usage() {
	fmt.Println("用法:")
	fmt.Println("  show <文件>            解析并列出 KEY=VALUE")
	fmt.Println("  get  <文件> <KEY>      取某个键的值")
	fmt.Println("  export <文件>          输出 export 语句")
	fmt.Println("  set  <文件> <KEY> <值> 新增或修改一个键并写回")
	fmt.Println("  del  <文件> <KEY>      删除一个键并写回")
}
