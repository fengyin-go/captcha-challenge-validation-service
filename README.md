# 验证码服务（captcha）

纯 Go 标准库实现的验证码服务后端，零第三方依赖。支持按场景生成/校验验证码、规则配置、校验记录与多维统计。

## 运行

```bash
cd origin
go run ./cmd/server
```

服务默认监听 `:8080`。可用环境变量：`PORT`、`ADDR`、`MAX_PAGE_SIZE`、`CAPTCHA_TTL`、`CAPTCHA_LENGTH`、`CAPTCHA_CHARSET`、`LOG_LEVEL`。

## 统一响应

```json
{ "code": 0, "message": "ok", "data": {} }
```

错误映射：字段校验失败→400，记录不存在→404，冲突→409，其他→500。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/scenes` | 创建场景 |
| GET | `/api/scenes` | 分页列表（支持 `status`、`keyword` 筛选） |
| GET | `/api/scenes/{id}` | 获取场景 |
| GET | `/api/scenes/by-code/{code}` | 按编码获取场景 |
| PUT | `/api/scenes/{id}` | 更新场景 |
| DELETE | `/api/scenes/{id}` | 删除场景 |
| POST | `/api/captchas` | 生成验证码（`scene_code`） |
| POST | `/api/captchas/regenerate` | 作废旧验证码并重新生成 |
| GET | `/api/captchas` | 分页列表（`scene_code`、`status` 筛选） |
| GET | `/api/captchas/{id}` | 获取验证码 |
| POST | `/api/captchas/{id}/verify` | 校验验证码（`code`、`ip`） |
| DELETE | `/api/captchas/{id}` | 删除验证码 |
| GET | `/api/verifications` | 分页列表（`captcha_id`、`scene_code`、`success` 筛选） |
| GET | `/api/verifications/{id}` | 获取校验记录 |
| POST | `/api/rules` | 创建规则 |
| GET | `/api/rules` | 分页列表（`scene_code` 筛选） |
| GET | `/api/rules/{id}` | 获取规则 |
| PUT | `/api/rules/{id}` | 更新规则 |
| DELETE | `/api/rules/{id}` | 删除规则 |
| GET | `/api/statistics/global` | 全局统计 |
| GET | `/api/statistics/scenes` | 场景维度统计 |
| GET | `/api/statistics/captchas/status` | 验证码状态分布 |
| GET | `/api/statistics/export` | 统计汇总导出 |
| GET | `/healthz` | 健康检查 |

## 业务说明

- 验证码生成使用场景/规则配置的字符集与长度，`crypto/rand` 随机采样。
- 校验支持尝试次数上限（超限置为 `expired`）、过期判断、大小写敏感开关、防重放（已使用/已过期不可再校验）。
- 内置 IP 维度限流（每分钟 10 次），防止暴力破解。
- 状态机：`active → verified`、`active → expired`。
