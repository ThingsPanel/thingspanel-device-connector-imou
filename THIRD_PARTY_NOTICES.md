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

本地缓存模块没有发现 LICENSE、COPYING 或 NOTICE 文件，GitHub License API 也没有返回可核验的许可元数据。再分发许可待 SDK 权利方确认。在确认前，不应声称该 SDK 为开源或将其许可归类为 MIT/Apache-2.0。连接器镜像包含该 SDK 编译结果，因此公开镜像的再分发权也需要一并确认。

## Imou API 文档与品牌

实现依据公开的 Imou Open Platform API 文档独立编写。本连接器不附带 Imou SDK、同类开源连接器代码、官方示例代码或 Imou 品牌资产。设备/API 兼容说明不表示 Imou 背书。使用 Imou 服务仍受服务方账户资格、API 条款和商标规则约束。
