# Bug 是什么
临时错误没有进入重试，超时路径还把失败暂存内容放入已提交快照。

# 如何触发
让发送器前两次返回临时错误，第三次恢复成功。

# 错误信息
`retry did not commit once`，实际返回 `context deadline exceeded` 且尝试次数为零。
