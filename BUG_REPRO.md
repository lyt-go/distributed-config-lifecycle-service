# Bug 是什么
取消的租户发布仍会提交，后续租户继承旧身份且资源占用不释放。

# 如何触发
先取消 tenant-a 发布，再提交 tenant-b 的正常发布。

# 错误信息
`cancelled publish leaked`，随后可见 tenant-b 结果携带 tenant-a 且 tenant-a lease 非零。
