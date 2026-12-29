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

### ThingsPanel SDK 固定版本核验

当前依赖是 `github.com/thingspanel/device-connector-sdk-go v1.1.0`。GitHub API 返回该仓库公开可见，当前 `main` 声明 Apache-2.0。记录到的 `main` commit 为 `01080bb994fe7c1f882da1a1d90f127b42854413`，其 LICENSE SHA-256 为 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`。当前分支许可文件不能单独证明固定版本的许可适用范围。

GitHub API 返回固定 tag `v1.1.0` 指向 commit `fa39f24ea7bdcbe781029ec515713e7804250134`，该 tag 不含 LICENSE、COPYING 或 NOTICE，模块缓存对应的 `go.mod` 也无许可声明。对 main 与本机 Go 模块缓存中的 v1.1.0 构建源文件逐路径比较 SHA-256，记录保存在 `.local/license-evidence/sdk-main/module-comparison.tsv`。`go.mod` 与 `connectorsdk_test.go` 相同；`connectorsdk.go`、`env.go`、`types.go` 不同；`platform.go` 和 `platform_test.go` 存在于 v1.1.0 模块，但当前 main 没有同路径文件。因此 main 上的 Apache-2.0 不能据此确认应用于 v1.1.0 的全部源代码。

用户本次授权 SDK v1.1.0 作为本插件依赖，并授权构建内部私有镜像。该第一方授权已记录为本任务内部使用和私有仓库/内部镜像的依据，不声称 v1.1.0 本身为 Apache-2.0 开源，也不扩展为对公众发布 SDK 衍生内容的许可。公开源码仓库和公开镜像保持关闭，直到权利方提供 v1.1.0 的许可文件或其他明确授权证据。私有 CI 可以继续用于隔离构建和内部验收。

## 当前 Go 依赖许可清单

按当前 `go.mod` 和 `go.sum` 的锁定版本检查 Go 模块缓存中的许可文本。每次调整依赖版本，都应重新核对许可证文件并更新此清单及随发行包提供的许可文本。

| 模块 | 版本 | 检出的许可 | 义务摘要 |
| --- | --- | --- | --- |
| `github.com/eclipse/paho.mqtt.golang` | `v1.5.0` | EPL-2.0，并随发行包提供 EDL-1.0 | 保留上游许可文本及适用的版权声明。若修改并分发 EPL 覆盖代码，需按 EPL 条款提供对应源代码。 |
| `github.com/gorilla/websocket` | `v1.5.3` | BSD-2-Clause 风格许可 | 源码再分发保留版权声明、条件和免责声明，二进制再分发在文档或材料中保留这些内容。 |
| `golang.org/x/net` | `v0.27.0` | BSD-3-Clause 风格许可 | 保留版权声明、条件和免责声明，不以权利人名义背书。 |
| `golang.org/x/sync` | `v0.7.0` | BSD-3-Clause 风格许可 | 保留版权声明、条件和免责声明，不以权利人名义背书。 |
| `github.com/thingspanel/device-connector-sdk-go` | `v1.1.0` | 固定 tag 未附许可；当前 main 是 Apache-2.0，但源码哈希与固定版本不全相同 | 本任务授权将固定版本作为插件依赖用于内部私有构建；禁止据此宣称公开授权。 |

许可证原文应保留在发行版的 `THIRD_PARTY_NOTICES.md` 或随包许可目录中。当前依赖检查依据本地 Go 模块缓存内与锁定版本对应的文件，不将 Go 工具链本身误记作应用依赖。

## 核验边界

- Imou 官方文档可用于独立实现公开 API 契约。保留来源链接、核验日期和逐项映射，不将签名播放地址写入持久化配置、日志或测试产物。
- 两个同类仓库的 MIT 元数据只证明其仓库声明了 MIT，不授予其商标、服务、账户或未提交资产的额外权利。
- 公开前需取得 SDK v1.1.0 的明确许可证据，并复核依赖树、容器 SBOM 与最终镜像中的许可文件。发生变化时更新本文。
