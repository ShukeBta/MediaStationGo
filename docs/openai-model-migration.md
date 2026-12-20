# OpenAI 默认模型迁移（2027 年 1 月）

[OpenAI 退役计划](https://developers.openai.com/api/docs/deprecations#upcoming-deprecations)列出 `gpt-4o-mini` 和 `gpt-4o-mini-2024-07-18` 将于 **2027-01-14** 停止 API 服务。[项目问题 #86](https://github.com/ShukeBta/MediaStationGo/issues/86) 跟踪该变更。仅影响已启用 AI、直接调用 OpenAI 且仍使用这些模型的实例，不影响媒体入库、登录或普通播放。

- 官方 OpenAI 地址未指定模型时，服务端默认使用 `gpt-6-luna`。已显式填写的模型（包括配置文件和环境变量中的旧 ID）不会被静默改写。兼容网关仍应填写其服务商提供的模型 ID。
- 如果保存过旧 ID，在测试实例的 AI 接口设置里确认当前 Base URL 是你的官方 OpenAI 端点，并核对它支持的模型。若支持，改为 `gpt-6-luna`。使用[区域数据驻留端点](https://developers.openai.com/api/docs/guides/data-residency)的实例应保留原端点，不要改成全球端点来绕过模型限制。可沿用 OpenAI Chat Completions，或选择 OpenAI Responses。更换协议时如页面提示重新填写密钥，请安全完成，不要把密钥写入日志或工单。
- 同时使用文件与管理面板配置时，不能仅凭 YAML 判断生效值。请在管理面板核对并保存启停与 Base URL，再查看 `/api/ai/status` 的 enabled、protocol 和 model，确认不会把请求发往非预期端点。
- 保存后分别实际发起智能搜索、推荐和多轮聊天；只看到配置已保存或接口状态正常，不代表模型请求成功。记录 HTTP 错误和延迟，但不要记录密钥或私有媒体详情。不应用此流程去改动第三方代理的模型。
- 退役日前可恢复原配置回退排查。退役后原模型无法作为回退目标；如迁移暂未验收，可关闭 AI，保留普通媒体功能。
