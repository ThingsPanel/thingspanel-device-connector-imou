# 许可证与来源核验

核验日期为 2026-12-29。结论仅涵盖公开仓库的 GitHub License API 元数据、当前 Go 模块依赖和本项目的独立实现计划，不代表对 Imou 商标、API 使用条款或 ThingsPanel SDK 再分发权的法律意见。

## 同类实现

以下仅核验仓库许可证元数据，作为“同类开源实现存在”的证据。开发时只参考公开接口行为和官方 API 文档，不复制、翻译或改写这些仓库的源代码、测试样例或文档内容。

| 仓库 | GitHub License API 结果 | API 返回的许可文件 | 结论 |
| --- | --- | --- | --- |
| [Imou-OpenPlatform/Imou-Home-Assistant](https://github.com/Imou-OpenPlatform/Imou-Home-Assistant) | MIT, `MIT License` | [LICENSE](https://github.com/Imou-OpenPlatform/Imou-Home-Assistant/blob/main/LICENSE) | 有明确宽松许可的同类实现 |
| [user2684/imouapi](https://github.com/user2684/imouapi) | MIT, `MIT License` | [LICENSE](https://github.com/user2684/imouapi/blob/master/LICENSE) | 有明确宽松许可的同类实现 |

核验使用 GitHub REST `GET /repos/{owner}/{repo}/license`，由 `gh api` 得到 SPDX ID、许可名称及 API 返回的许可文件链接。匿名 API 当时触发速率限制，随后由本机已配置的 GitHub CLI 完成同一接口核验。没有读取或复制这两个仓库的源文件。

## 本项目许可建议

建议本项目独立编写的源代码、测试和原创文档采用 MIT。理由是已找到采用 MIT 的同类开源实现，MIT 条款简短且宽松，符合要求的开源与宽松许可方向。该建议覆盖本仓库原创内容，不覆盖供应商资料、ThingsPanel SDK 或 Go 模块依赖。

MIT 许可文件应由项目负责人确认仓库版权主体与年份后加入。仅从协议字段和官方公开规范独立编写实现，不将第三方仓库实现片段、非公开凭据、签名材料或受限资料纳入提交。

### 尚待确认的 SDK 权利

项目当前依赖 `github.com/thingspanel/device-connector-sdk-go v1.1.0`。本机 Go 模块缓存中的该版本未包含 LICENSE、COPYING 或 NOTICE 文件，模块 `go.mod` 也没有许可声明。GitHub License API 查询未能为该仓库取得有效许可元数据。因此，SDK 的复制、分发和随容器镜像再分发权尚无证据。独立源代码可先按 MIT 准备，但公开源代码仓库和推送含 SDK 的镜像前，应取得 ThingsPanel SDK 的明确许可证据，或由 SDK 权利方确认现有依赖和二进制再分发方式。不得把“模块可下载”当作开源许可。

## 当前 Go 依赖许可清单

按当前 `go.mod` 和 `go.sum` 的锁定版本检查 Go 模块缓存中的许可文本。每次调整依赖版本，都应重新核对许可证文件并更新此清单及随发行包提供的许可文本。

| 模块 | 版本 | 检出的许可 | 义务摘要 |
| --- | --- | --- | --- |
| `github.com/eclipse/paho.mqtt.golang` | `v1.5.0` | EPL-2.0，并随发行包提供 EDL-1.0 | 保留上游许可文本及适用的版权声明。若修改并分发 EPL 覆盖代码，需按 EPL 条款提供对应源代码。 |
| `github.com/gorilla/websocket` | `v1.5.3` | BSD-2-Clause 风格许可 | 源码再分发保留版权声明、条件和免责声明，二进制再分发在文档或材料中保留这些内容。 |
| `golang.org/x/net` | `v0.27.0` | BSD-3-Clause 风格许可 | 保留版权声明、条件和免责声明，不以权利人名义背书。 |
| `golang.org/x/sync` | `v0.7.0` | BSD-3-Clause 风格许可 | 保留版权声明、条件和免责声明，不以权利人名义背书。 |
| `github.com/thingspanel/device-connector-sdk-go` | `v1.1.0` | 未核实 | 上述许可文件在缓存模块中缺失，公开授权待权利方确认。 |

许可证原文应保留在发行版的 `THIRD_PARTY_NOTICES.md` 或随包许可目录中。当前依赖检查依据本地 Go 模块缓存内与锁定版本对应的文件，不将 Go 工具链本身误记作应用依赖。

## 核验边界

- Imou 官方文档可用于独立实现公开 API 契约。保留来源链接、核验日期和逐项映射，不将签名播放地址写入持久化配置、日志或测试产物。
- 两个同类仓库的 MIT 元数据只证明其仓库声明了 MIT，不授予其商标、服务、账户或未提交资产的额外权利。
- 公开前需复核 GitHub API 许可结果、依赖树、SDK 许可、容器 SBOM 与最终镜像中的许可文件。发生变化时更新本文。
