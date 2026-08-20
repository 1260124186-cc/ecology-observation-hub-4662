# 项目与标准命令
本题验证森林观测站点选择器只展示当前可采样站点。

# 环境构建与编译
```bash
go test ./internal/service -run '^TestPausedSitesDoNotAppearInAvailableSitePicker$' -count=1
```

# 故障触发步骤
1. 创建一个可用站点和一个暂停站点。
2. 通过站点选择器查询 north 区域。
3. 观察返回列表仍包含暂停站点。

# 实际错误输出
```text
expected only available site, got ... site-paused ...
```

# 期望行为
暂停站点不应出现在可用站点选择器中。
