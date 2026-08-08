# go-env

想临时起个服务、查个 IP、探个端口，还要装一堆东西？没必要。

```bash
go run . show .env        # 列出 KEY=VALUE（支持 # 注释、空行、带引号 VALUE）
go run . get .env API_KEY # 取单个键
go run . export .env      # 输出可被 shell eval/source 的 export 语句
go run . set .env NEW_KEY "new value"   # 新增/修改并写回
go run . del .env OLD_KEY              # 删除并写回
```
