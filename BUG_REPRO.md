# Bug 是什么
批处理 channel 提前结束，只消费首条事件，同时截断内容并清空后续租户身份。

# 如何触发
一次批量发布 a、b、c 三条配置，其中 a 含两段值。

# 错误信息
`batch was not drained: results=0 calls=1`。
