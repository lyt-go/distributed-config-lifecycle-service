# Bug 是什么
相同租户版本的重放再次触发发送副作用，并用新内容覆盖首次结果。

# 如何触发
先发布 one，再以同一租户和版本重放 two。

# 错误信息
`replay duplicated side effect`，发送调用次数变为 2。
