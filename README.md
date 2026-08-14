# linechunk

把字节流切成固定大小的 chunk，再交给下游处理。

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
go run ./cmd/chunk -size 3
```
