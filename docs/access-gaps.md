# 凭据与私有镜像安装缺口

核验范围仅包括已授权的 ThingsPanel 本地验收索引及其授权/账号元数据、当前只读的 Connector Agent 源码与插件目录样例、GitHub CLI 权限摘要和 Docker 客户端认证配置元数据。没有读取 secret 值，没有搜索其他项目 `.env`，没有调用 Imou 云端或执行镜像拉取。

## 本地验收授权索引

索引路径为 `/Users/junhong/.config/thingspanel/local-acceptance/index.json`。索引本身和其引用的 26 个授权/账号 JSON 元数据文件均未发现 Imou 或乐橙字段。账号 JSON 的字段存在性检查中，`password` 字段存在，`appId`/`app_id`、`appSecret`/`app_secret`、`client_id`/`client_secret`、`access_token`、`refresh_token` 和 `auth_code` 均不存在。检查结果只包含路径和字段存在布尔值，保存在 `.local/followup/access/index-audit.json`。

索引引用的 ThingsPanel 本地账号、AUTH_CODE 和许可证文件存在记录，但它们属于 ThingsPanel 本地验收环境。它们不是 Imou 开放平台凭据，不应填入 Imou 租户表单。已有本地平台账户授权无需再次向用户索取。

## Agent 与插件目录的私有镜像支持

只读核验路径为 `/Volumes/KIOXIA/code/thingspanel-installer-develop-review/agent/`。

- 插件目录 `CatalogEntry` 使用 `image_id` 保存镜像在本机 Docker Engine 中的 image ID，公开投影含 `image_present`。插件准备流程只对 image ID 调用 Docker Engine inspect，没有从 catalog 地址拉取插件镜像。
- 当前 catalog schema 没有 registry URL、registry username/password、`registry_auth` 或 image pull secret 字段。Kit 的 `plugin-catalog-entry.example.json` 同样没有 registry 认证字段。
- Agent 升级辅助 `docker_ops.go` 有镜像拉取接口，源码注释明确标为匿名拉取。请求未带 `X-Registry-Auth`，也没有读取 Docker CLI 的 `config.json` 或 credential helper。因此 Agent 不会继承宿主的 Docker credential store 来拉取私有 GHCR 镜像。
- Kit 发布指南要求先在目标主机拉取或导入镜像，再在签名目录中使用 `docker image inspect --format '{{.Id}}' IMAGE` 得到的本机 image ID。GHCR 的 OCI manifest/index digest 与此处的 image config ID 用途不同。多架构镜像需在每种目标架构上拉取并登记对应本机 ID。

结论是，私有 GHCR 镜像可由操作员通过已认证的 Docker CLI 预拉取到目标主机。Agent 之后只能使用已存在的本机 image ID 安装。Agent 自己无法用宿主 credential store 读取私有镜像。

## 正式 Agent 发布版与持久卷支持

Agent 仓库由本地只读 remote 确认是 [ThingsPanel/thingspanel-installer](https://github.com/ThingsPanel/thingspanel-installer)。GitHub Releases 中最新的安装器版本 `v1.4.10`（2026-12-27）没有 `tp-agent-linux-*` 附件。最新包含 Agent 附件的正式 tag 是 [`plugin-connectors-v1.0.11`](https://github.com/ThingsPanel/thingspanel-installer/releases/tag/plugin-connectors-v1.0.11)，发布时间为 2026-12-28，tag commit 为 `457e09253880f945ea28ed414ee2d7983889eeb1`。

官方 Release API 给出的 `tp-agent-linux-amd64` SHA-256 为 `baf9c6f92c012e97fe4797d029ffd16b3484ccbbcb097ff580699ccd08473656`，下载到本地后的 SHA-256 相同。arm64 附件的 Release API SHA-256 为 `99882cf93a7d7e090ee0d76aa637538bc1a2d9590a690adae927149b63329c64`。证据文件为 `.local/followup/access/agent-release-evidence.json`，amd64 二进制与公开发布的 Agent patch 均保存在该 `.local` 证据目录。没有运行或安装这些二进制。

amd64 二进制内嵌 Go module 信息为 `thingspanel-installer-agent-state (devel)`，`go1.26.11`，没有 `vcs.revision`。因此 Release tag/commit 可证明发布条目的来源，无法证明该二进制内部确切源码 commit。tag 所带的官方 Agent patch 增加了按需镜像归档交付字段，没有增加 `volumes` 字段。对实际发布二进制进行只读静态检查，可见 `image_archive_sha256` 字段，没有 `json:"volumes"`、`CatalogVolume` 或 `expectedMounts` 标识。结合主代理对当前正式 Agent 的实测（准备接口返回成功，但容器 `Mounts=[]`），本次未找到可确认支持插件 catalog 持久卷的正式发布 Agent。

本地 develop 源码里出现的 `CatalogVolume`、`expectedMounts` 和卷生命周期测试属于未发布开发材料，不作为正式 Agent 的通过证据。没有在任何现有 Agent 主机启动或替换候选版本。

对持久状态插件，需由 Agent 维护方发布并确认以下能力后才可进行正式安装验收：

1. 签名 catalog schema 读取并校验 `volumes` 数组中的 `key`、容器内绝对 `destination` 和 `mode`（`rw` 或 `ro`）。不接受 catalog 提供宿主机路径。
2. Agent 在容器准备请求中把声明的存储映射到 Docker named volume，并按目标 `mode` 设置读写权限。Prepare 返回成功后，Docker Inspect 必须显示准确的 `Mounts` 项，不能只依赖 HTTP 200。
3. Volume 名称由安装宿主、插件安装实例和 volume key 隔离生成，租户实例之间数据不共享。插件升级或 Agent 重启后数据保持，明确卸载行为并验证只清理该实例卷。
4. 保留 `User=65534:65534`、`ReadonlyRootfs=true`、丢弃额外 capabilities、不挂任意宿主目录的安全条件。
5. 以正式 Release 中的 amd64/arm64 Agent 二进制、tag/commit、资产 SHA-256 和发布说明作为验收对象。若二进制缺少 VCS commit，维护方须提供可核验的构建来源或正式发布证明。

当前正式 Agent 对持久卷的支持未获确认。因此暂停本插件的正式签名目录安装和平台读回，不以 develop 源码构建候选 Agent 冒充发布版验收。

## 当前权限摘要

- `gh auth status` 显示当前 GitHub CLI OAuth scopes 为 `gist`、`read:org`、`repo`、`workflow`，不包含 `read:packages` 或 `write:packages`。
- `~/.docker/config.json` 的元数据表明 `ghcr.io` 认证条目存在，credential store 已配置。没有读取其账号、token 或 credential helper 返回值，因此不能据此确认该凭据具备该镜像的读取权。
- 本次未执行 `docker pull`。由项目负责人对目标固定 digest 执行实际拉取，以验证 credential store 当前是否有 GHCR package read 权限。GitHub 文档说明，classic PAT 下载私有容器镜像需要 `read:packages`，同时账户须对该 package 有读取权限，见 [GitHub Container registry authentication](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)。

## 仍需用户提供的内容

现有 ThingsPanel 本地验收账号和授权已记录，不需要重复索取平台凭据。完成真实 Imou 云端验收唯一缺少的是专用于本次测试的 Imou Open Platform `appId` 和 `appSecret`，以及明确允许测试的 Imou 账号/设备通道范围。请由用户把凭据放入本机受保护的 secret 文件或现有安全凭据管理器，再由项目负责人显式配置到隔离验收环境。不要通过聊天、Git、日志或签名目录传递这些值。

私有 GHCR 是否能被当前本机凭据拉取由项目负责人执行固定 digest 的 `docker pull` 验证。若验证失败，再补充或修正仅有该 package 读取权限的 GHCR 凭据；当前阶段不要求用户另行提供平台账号，也不要求提高为写入或删除 package 的权限。


## 主执行者补充实测与解决路径

旧已投稿0.1.0固定镜像在当前主机实际pull返回manifest unknown，不能仅凭本机存在GHCR认证条目声称可拉。0.1.1最终制品已由CI从私有GHCR按不可变manifest拉取并导出匹配架构离线包；主执行者验证归档SHA、完整OCI链和本机RootFS后真实docker load，再用正式Agent签名prepare/grant/activate与生产入口运行。因此普通部署可以使用公开离线包，无需为本次安装额外提供GHCR凭据。

正式Agent基本安装及平台对账已实际通过；只剩“告警持久化自动安装”因正式Agent不挂/state卷而未通过。维护方需发布支持签名catalog volumes的正式Agent，并验证实际named-volume Mounts、非root可写、重启/升级保留和实例隔离。不能据开发分支声明已支持，也不能给容器临时目录冒充持久化。
