# Bug 是什么
重试耗尽的发布没有释放租户 lease，下一次成功发布后仍残留占用。

# 如何触发
同一租户先执行连续失败发布，再执行一次正常发布。

# 错误信息
`lease leaked after retry exhaustion`。
