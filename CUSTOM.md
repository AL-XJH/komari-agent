# AL-XJH 定制版维护与安装

## 分支约定

- `main` 原样同步 [komari-monitor/komari-agent](https://github.com/komari-monitor/komari-agent) 的 `main`，不保存定制提交。
- `custom` 保存定制和上游合并，替代原 `upgrade/komari-suite`。
- 仓库默认分支保持 `main`。安装定制版使用 [Releases](https://github.com/AL-XJH/komari-agent/releases)，源码开发切换到 `custom`。

## 本次发行版

[2.7.10](https://github.com/AL-XJH/komari-agent/releases/tag/2.7.10)

定制客户端版本号从 `2.x.x` 起编（首版 `2.7.10` 对应上游 1.7.10 代码基线），避免与上游 `1.7.x` 同号混淆；`VERSION`、Release tag 与二进制 `CurrentVersion` 保持一致。

Agent 的 Linux amd64 和 arm64 二进制及 `install.sh` 位于 Release 资产中。安装参数沿用现有面板地址和节点令牌。更新仓库保持 AL-XJH/komari-agent，资产名兼容安装器和面板自动更新。

下载后在资产所在目录运行 `sha256sum --check SHA256SUMS`。按需下载时可仅校验实际使用的文件，保留 LICENSE 等许可材料。

Linux 二进制已完成生产构建，amd64 通过隔离 Linux 升级与上报验证。arm64 已交叉编译并检查 ELF，尚无 arm64 运行验证。没有访问或修改生产服务器。

## 后续同步

在已配置 upstream 远端的仓库内运行以下命令。主线推送使用正常的快进检查，发生历史改写时先复核差异。

```bash
git fetch upstream main
git push origin refs/remotes/upstream/main:refs/heads/main
git switch custom
git merge upstream/main
```

确认测试和构建通过后再推送 `custom`。本次没有设置定时同步任务。

