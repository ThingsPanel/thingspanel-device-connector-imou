# 乐橙中国 OpenAPI 客户端契约

核查日期：2026-12-29。按官方文字独立实现，没有复制 SDK 或厂商代码。Go SDK 依赖由仓库 go.mod 保持 v1.1.0。

## 已核实的方法与字段

| 资料 | 本插件采用的契约 |
| --- | --- |
| https://open.imou.com/document/api/conventions/sign/ | system.ver=1.0，秒级时间，随机 nonce；secret 的 SHA256 小写 hex 字符串作为 HMAC-SHA256 密钥，签名原文按 time、nonce、appSecret 顺序排列，再 base64。官方固定向量已测试。未采用历史 MD5 签名。 |
| https://open.imou.com/document/api/accessToken/ | POST /openapi/accessToken，空业务参数；data.accessToken 与 expireTime（剩余秒）。仅内存缓存，提前 60 秒续期，TK1002 后仅重取并重试一次。 |
| https://open.imou.com/document/api/deviceList/ | POST /openapi/deviceList；queryRange 使用 1-100、101-200 等闭区间，最多每页 100 条。使用实际 devices 长度结束分页，重复设备页报错，最多 1001 页。deviceId/name/deviceModel/deviceCatalog/status；channels.channelId/channelName/channelOnline。该接口列于官方遗留目录，但仍有完整方法页。 |
| https://open.imou.com/document/api/getLiveStreamInfo/ | deviceId/channelId；streams.streamId/status/hls。只返回请求码流中开启且为 HTTPS 的地址。 |
| https://open.imou.com/document/api/bindDeviceLive/ | 查询明确返回 LV1002/LV1005 时才按需创建，参数 deviceId/channelId/streamId/liveMode=cdn，再查询完整列表。已存在 LV1001 时再查询，不解绑、不修改计划。 |
| https://open.imou.com/document/guides/video/live-address/ | 首次创建返回 HTTP 地址，完整查询包含 HTTPS；直播地址是敏感信息。仅将 HLS 返回当前调用方，不缓存、持久化或输出日志，不编造过期时间。厂商直播创建会改变厂商端直播资源。 |

生产入口固定 https://openapi.lechange.cn/openapi，禁止重定向。包内测试可注入 loopback httptest 服务。错误仅含方法、HTTP 状态或受限错误码，不回显响应 msg/body、凭据或请求 URL。播放地址不由本插件访问，不转流、不存储媒体。

## 消息通道证据缺口

https://open.imou.com/document/guides/events/pull/ 明确列出 pullMessages 参数 token/group/limit/autoCommit（JSON false），固定 group1/group2/group3，limit 不超过 500；响应 messages/msgId/msgType/msgBody/count/hasMore/offsetReset；业务成功后 commitOffset；无 pending 时 MC1003。消费层应使用 msgId 去重，成功投递后确认，失败保持未确认，组内串行。

但截至核查日期，该指南中 pullMessages、commitOffset 链接均指回指南自身；/document/api/pullMessages/ 和 /document/api/commitOffset/ 不可访问，官方 sitemap 也无这两页。**当前客户端按公共方法路径约定实现 /openapi/pullMessages 与 /openapi/commitOffset，后者业务参数仅 group/token；此路径及 commit 参数不能视为已获独立方法页实证，须在获得消息通道账号/厂商 SDK 公开契约后核验。** 不虚构消费 ID、偏移量参数或回拨功能。

已完成的是基于上述教程与合成响应的客户端及模拟验证；尚非真实消息通道验收。若厂商实际契约不同，应在启用真实消费前修正客户端与对应模拟，不以模拟替代证明。

## 可复现验证

```sh
go test -race imou_client.go imou_client_test.go
```

覆盖官方签名向量、分页通道、TK1002 单次刷新、token 缓存与到期续期、手动确认请求、按需创建及 HTTPS 选择、错误脱敏、外部域名拒绝和重定向阻断。全部响应及凭据除官方公开签名向量外均为合成数据。真实设备、真实账号权限和播放可用性未由这些测试证明。
