# Bug 是什么
复用状态没有清理租户身份，tenant-b 的响应、下游事件和快照被 tenant-a 污染。

# 如何触发
依次发布 tenant-a/alpha 与 tenant-b/beta。

# 错误信息
`tenant identity crossed requests`，第二个结果仍显示 tenant-a。
