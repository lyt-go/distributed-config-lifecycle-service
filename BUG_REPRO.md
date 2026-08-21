# Bug 是什么
装有 nil 指针的发送器接口通过可用性判断，调用时 panic，并提前留下提交快照。

# 如何触发
用 typed-nil 发送器创建服务后发起配置发布。

# 错误信息
`typed nil sender panicked: runtime error: invalid memory address or nil pointer dereference`。
