# 第三方软件与许可证

本文件依据当前 `go.mod` / `go.sum` 中的版本生成。重新打包或升级依赖时，应重新核对依赖树，并在实际发布制品中附上本文件和下列上游许可文本。

## Eclipse Paho MQTT Go client v1.5.0

上游：<https://github.com/eclipse-paho/paho.mqtt.golang>

许可：Eclipse Public License 2.0 (EPL-2.0)，发行材料同时包含 Eclipse Distribution License 1.0 (EDL-1.0)。完整文本见上游 `LICENSE` 文件，也可在 <https://www.eclipse.org/legal/epl-2.0/> 和 <https://www.eclipse.org/org/documents/edl-v10.php> 查阅。再分发时保留随模块发布的完整许可文本。修改并分发 EPL 覆盖代码时，遵守 EPL 对应源代码提供条款。

## Gorilla WebSocket v1.5.3

上游：<https://github.com/gorilla/websocket>

许可：BSD-2-Clause 风格许可。再分发源码或二进制时保留模块内 `LICENSE` 的版权声明、条件和免责声明。

## Go Networking Subrepository `golang.org/x/net` v0.27.0

上游：<https://go.googlesource.com/net>

许可：BSD-3-Clause 风格许可。再分发源码或二进制时保留模块内 `LICENSE` 的版权声明、条件和免责声明。

## Go Concurrency Subrepository `golang.org/x/sync` v0.7.0

上游：<https://go.googlesource.com/sync>

许可：BSD-3-Clause 风格许可。再分发源码或二进制时保留模块内 `LICENSE` 的版权声明、条件和免责声明。

## ThingsPanel Device Connector SDK Go v1.1.0

上游模块：<https://github.com/ThingsPanel/device-connector-sdk-go/tree/v1.1.0>

许可：Apache License, Version 2.0。官方固定 commit `01080bb994fe7c1f882da1a1d90f127b42854413` 的 [LICENSE_SCOPE.md](https://github.com/ThingsPanel/device-connector-sdk-go/blob/01080bb994fe7c1f882da1a1d90f127b42854413/LICENSE_SCOPE.md) 明确将授权追溯适用于 `v1.1.0`、commit `fa39f24ea7bdcbe781029ec515713e7804250134` 的 ThingsPanel 所有材料。旧模块归档未附许可文件；再分发时必须随 SDK 及其既有 notices 附上这份授权范围声明和完整 Apache-2.0 LICENSE。

本发行材料原文副本：[SDK LICENSE](licenses/sdk-LICENSE)、[SDK 授权范围](licenses/sdk-LICENSE_SCOPE.md)。保留版权及适用专利、商标、归属和第三方 notices；修改 SDK 文件时标注变更。SDK 的 Apache-2.0 不覆盖本连接器其他独立组件或第三方依赖，不授予商标权。本连接器原创材料继续 MIT。完整证据和旧镜像补件要求见 [许可证据](docs/license-evidence.md)。

## Imou API 文档与品牌

实现依据公开的 Imou Open Platform API 文档独立编写。本连接器不附带 Imou SDK、同类开源连接器代码、官方示例代码或 Imou 品牌资产。设备/API 兼容说明不表示 Imou 背书。使用 Imou 服务仍受服务方账户资格、API 条款和商标规则约束。

## Go 标准库

镜像中的连接器二进制包含 Go 标准库。Docker 构建会把所用 Go 发行版的原始 LICENSE 放入 `/usr/share/licenses/imou/GO-LICENSE`，保留标准库的 BSD 许可与版权声明。Go 工具链本身不随运行时镜像分发。
