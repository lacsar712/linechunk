# linechunk

把字节流切成固定大小的 chunk，再交给下游处理。

## 构建 / 测试

```bash
go build ./...
go test ./... -count=1
go run ./cmd/chunk
```

## 复现（有 Bug 的 base）

在修前树上，修改某一 chunk 会污染原始输入或其他 chunk；见 `BUG_REPRO.md`。
