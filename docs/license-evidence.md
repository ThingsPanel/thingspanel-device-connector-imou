# 许可证与来源核验

核验日期为 2026-12-29。结论涵盖公开仓库的 GitHub License API 元数据、固定 Go 模块源码、当前依赖许可和本次明确授予的第一方模板使用授权，不代表对 Imou 商标或 API 使用条款的法律意见。

## 同类实现

以下仅核验仓库许可证元数据，作为“同类开源实现存在”的证据。开发时只参考公开接口行为和官方 API 文档，不复制、翻译或改写这些仓库的源代码、测试样例或文档内容。

| 仓库 | GitHub License API 结果 | API 返回的许可文件 | 结论 |
| --- | --- | --- | --- |
| [Imou-OpenPlatform/Imou-Home-Assistant](https://github.com/Imou-OpenPlatform/Imou-Home-Assistant) | MIT, `MIT License` | [LICENSE](https://github.com/Imou-OpenPlatform/Imou-Home-Assistant/blob/main/LICENSE) | 有明确宽松许可的同类实现 |
| [user2684/imouapi](https://github.com/user2684/imouapi) | MIT, `MIT License` | [LICENSE](https://github.com/user2684/imouapi/blob/master/LICENSE) | 有明确宽松许可的同类实现 |

核验使用 GitHub REST `GET /repos/{owner}/{repo}/license`，由 `gh api` 得到 SPDX ID、许可名称及 API 返回的许可文件链接。匿名 API 当时触发速率限制，随后由本机已配置的 GitHub CLI 完成同一接口核验。没有读取或复制这两个仓库的源文件。

## 本项目许可

本仓库根目录现有 `LICENSE` 将原创源代码、测试和原创文档标为 MIT。已有两项 MIT 同类实现，采用该宽松许可符合本次开源条件。该许可只覆盖本仓库中有权许可的内容，不替代供应商资料、ThingsPanel SDK 或 Go 模块依赖各自的许可。

项目发起人已明确授权本任务从 ThingsPanel Connector Kit 复制完整模板，作为本项目独立连接器基础，并授权为本插件使用 SDK 依赖、构建内部镜像。Kit 根目录本身没有 LICENSE，中文 README 明确说明完整模板目录可复制，开发 Skill 同样要求复制完整模板。该授权是当前任务的第一方使用依据，不等同于 Kit 已按 MIT 许可发布，也不授权将 Kit 其他部分或 SDK 源码向公众再分发。源代码按官方 Imou API 文档独立实现，不纳入两个同类仓库的代码、非公开凭据、签名材料或受限资料。

### ThingsPanel SDK 固定版本核验（2026-12-29 更新）

**原固定版本许可证据阻塞已解除。** 本次从官方仓库固定 commit `01080bb994fe7c1f882da1a1d90f127b42854413` 取得 [LICENSE_SCOPE.md](https://github.com/ThingsPanel/device-connector-sdk-go/blob/01080bb994fe7c1f882da1a1d90f127b42854413/LICENSE_SCOPE.md) 和 [Apache-2.0 LICENSE](https://github.com/ThingsPanel/device-connector-sdk-go/blob/01080bb994fe7c1f882da1a1d90f127b42854413/LICENSE)。范围声明明确列出 `v1.1.0` 的完整 commit `fa39f24ea7bdcbe781029ec515713e7804250134`，并说明授权覆盖较早源码快照和现有连接器使用的 SDK，并非仅限未来发行。GitHub tag API 本次再次确认 v1.1.0 指向该 commit。旧归档确实没有许可文本；该声明承认这一事实，并要求分发旧归档代码时附带 LICENSE、范围声明和既有 notices。无需修改旧 tag、Go module checksum 或升级依赖即可获得此范围授权。

原文副本现为 `licenses/sdk-LICENSE`、`licenses/sdk-LICENSE_SCOPE.md`。SHA-256 分别是 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30` 和 `33bac5688a6e1e280af73815822fe749663efe1bf70e610526cef19cbbb4cbcd`。GitHub Contents 元数据、固定 commit tree、tag ref 及核验摘要保存于 `.local/followup/license/`。v1.1.0 tree 未发现 LICENSE、COPYING 或 NOTICE；不能虚称旧归档原本附有这些文件。

这一 Apache-2.0 授权支持覆盖版本 SDK 的源码及二进制分发，因而也覆盖内部旧镜像所包含的同一 SDK 材料；但它不会自动补齐旧镜像缺失的许可副本。**已有不可变镜像若未带 SDK LICENSE 和 LICENSE_SCOPE.md，应重建新 digest 后再供后续分发；不能把补文档描述成旧 digest 已修复。** 镜像中已检查的 Dockerfile 会 COPY 整个 `licenses/` 到 `/usr/share/licenses/imou/dependencies/`，新构建会纳入这两个文件；本次未构建镜像，最终制品仍需核查。

SDK Apache-2.0 不要求把独立原创连接器改为 Apache-2.0；独立原创部分可继续按 MIT 公开，保留 SDK 自己的 Apache-2.0 范围、许可和 notices。该范围声明不授予 Kit 模板、平台、企业/云组件或第三方材料许可，本项目模板权利仍依据上文独立的第一方授权，不能把 SDK 范围声明套用到 Kit。两个同类仓库 MIT 元数据本次复核仍一致（官方 IMOU 版权 2024；imouapi 版权 2022 user2684），没有复制其代码。

再分发义务：附完整 Apache-2.0 LICENSE 和本范围声明；保留适用版权、专利、商标、归属和第三方 notices；若修改 SDK 覆盖文件，明确标注变更；若有上游 NOTICE，保留适用内容（本次固定 tag tree 未发现该文件）。Apache-2.0 的专利授权及终止条件仍适用，不提供商标许可。依赖和 Go 标准库继续各自许可。

## 当前 Go 依赖许可清单

按当前 `go.mod` 和 `go.sum` 的锁定版本检查 Go 模块缓存中的许可文本。每次调整依赖版本，都应重新核对许可证文件并更新此清单及随发行包提供的许可文本。

| 模块 | 版本 | 检出的许可 | 义务摘要 |
| --- | --- | --- | --- |
| `github.com/eclipse/paho.mqtt.golang` | `v1.5.0` | EPL-2.0，并随发行包提供 EDL-1.0 | 保留上游许可文本及适用的版权声明。若修改并分发 EPL 覆盖代码，需按 EPL 条款提供对应源代码。 |
| `github.com/gorilla/websocket` | `v1.5.3` | BSD-2-Clause 风格许可 | 源码再分发保留版权声明、条件和免责声明，二进制再分发在文档或材料中保留这些内容。 |
| `golang.org/x/net` | `v0.27.0` | BSD-3-Clause 风格许可 | 保留版权声明、条件和免责声明，不以权利人名义背书。 |
| `golang.org/x/sync` | `v0.7.0` | BSD-3-Clause 风格许可 | 保留版权声明、条件和免责声明，不以权利人名义背书。 |
| `github.com/thingspanel/device-connector-sdk-go` | `v1.1.0` | Apache-2.0；官方 LICENSE_SCOPE.md 明确追溯覆盖固定 commit | 再分发时附 LICENSE、LICENSE_SCOPE.md 及适用 notices；修改 SDK 时标注变更。 |

许可证原文应保留在发行版的 `THIRD_PARTY_NOTICES.md` 或随包许可目录中。当前依赖检查依据本地 Go 模块缓存内与锁定版本对应的文件，不将 Go 工具链本身误记作应用依赖。

## 核验边界

- Imou 官方文档可用于独立实现公开 API 契约。保留来源链接、核验日期和逐项映射，不将签名播放地址写入持久化配置、日志或测试产物。
- 两个同类仓库的 MIT 元数据只证明其仓库声明了 MIT，不授予其商标、服务、账户或未提交资产的额外权利。
- SDK v1.1.0 的明确范围授权现已取得；公开制品前仍须复核依赖树、容器 SBOM 和最终镜像包含完整许可副本。本文不表示已经改变仓库/镜像可见性或完成投稿。
