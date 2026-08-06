// go-env 是一个零依赖的 .env 文件解析/查看工具（不依赖 godotenv）。
// 子命令：
//   show <文件>          解析并列出 KEY=VALUE
//   get  <文件> <KEY>     取某个键的值
//   export <文件>         输出可被 shell `eval`/source 的 export 语句
// 支持 # 注释、空行、VALUE 带引号。
// 例：
//   go run . show .env
//   go run . get .env API_KEY
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		usage()
		os.Exit(1)
	}
	cmd, file := os.Args[1], os.Args[2]
	m := parseEnv(file)

	switch cmd {
	case "show":
		for k, v := range m {
			fmt.Printf("%s=%s\n", k, v)
		}
	case "get":
		if len(os.Args) < 4 {
			fmt.Println("用法: go-env get <文件> <KEY>")
			os.Exit(1)
		}
		fmt.Println(m[os.Args[3]])
	case "export":
		for k, v := range m {
			fmt.Printf("export %s=%q\n", k, v)
		}
	default:
		usage()
		os.Exit(1)
	}
}

// parseEnv 读取 .env 文件，返回键值映射。
func parseEnv(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "打开失败: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	out := map[string]string{}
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
		out[key] = val
	}
	return out
}

func usage() {
	fmt.Println("用法:")
	fmt.Println("  show <文件>       解析并列出 KEY=VALUE")
	fmt.Println("  get  <文件> <KEY>  取某个键的值")
	fmt.Println("  export <文件>      输出 export 语句")
}
