# Bug 是什么
取消信号在入口和 worker 间丢失，后台继续发送并错误提交，lease 也持续增长。

# 如何触发
创建已取消的请求上下文后发起配置发布。

# 错误信息
`cancelled worker continued`，可见 calls=1、published 和 committed=true。
