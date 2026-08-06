# go-env

零依赖的 `.env` 文件解析工具（不依赖 godotenv）。

## 功能

- `show`：解析并列出 KEY=VALUE（支持 # 注释、空行、带引号 VALUE）
- `get`：取单个键
- `export`：输出可被 shell `eval`/`source` 的 export 语句

## 用法

```bash
go run . show .env
go run . get .env API_KEY
go run . export .env
```
