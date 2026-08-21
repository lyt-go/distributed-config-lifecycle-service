# Bug 是什么
发送器 panic 被恢复成成功，半初始化发布内容进入已提交快照。

# 如何触发
使用首次发送会 panic 的发布器提交配置。

# 错误信息
`panic became success`，结果状态为 published 且 committed=true。
