# go-env

项目里几十个环境变量，看一遍、改一个、导出给 shell 用，全靠手敲容易漏。

```bash
go run . show .env        # 列出 KEY=VALUE（支持 # 注释、空行、带引号 VALUE）
go run . get .env API_KEY # 取单个键
go run . export .env      # 输出可被 shell eval/source 的 export 语句
go run . set .env NEW_KEY "new value"   # 新增/修改并写回
go run . del .env OLD_KEY              # 删除并写回
```
