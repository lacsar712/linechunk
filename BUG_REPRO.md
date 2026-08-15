# Bug 复现说明

## Bug 是什么

`SplitBytes` 把输入按 `MaxBytes` 切开时，返回的每个 chunk 直接引用原 `[]byte` 的底层数组（切片别名）。调用方修改某一 chunk 的字节，会改写原始输入，并可能通过共享 capacity 污染后续 chunk。

## 如何触发

```bash
go test ./internal/chunker/ -run TestSplitBytesIndependent -count=1 -v
# 或本轨迹新建：
go test ./internal/chunker/ -run 'TestSplitBytesChunkIsolation|TestSplitBytesChunksAreIndependentCopies' -count=1 -v
```

## 错误信息（修前）

```
mutating chunk mutated source: "Zbcdefghij"
# 或
source mutated by chunk edit: ...
chunk 0 cap=10 len=3, not an independent copy
```

修后上述测试应全部 PASS；`go test ./... -count=1` 全绿。
