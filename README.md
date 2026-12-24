# SHH_SERVER

#### 介绍
SHH 后端

#### 软件架构
软件架构说明


#### 安装教程

1.  xxxx
2.  xxxx
3.  xxxx

#### 使用说明

在 `admin/cmd/setting.yaml` 中设置 `auth.notify`，重启后生效。个人注册、后台新增用户和批量导入新用户都要求填写邮箱和手机号。后台创建账号不需要向用户索取验证码。

| auth.notify | 个人注册 | 忘记密码 |
| --- | --- | --- |
| `none`（默认） | 直接注册 | 请管理员重置 |
| `email` | 校验邮箱验证码 | 用账号和已绑定邮箱获取重置码 |
| `sms` | 校验短信验证码 | 用账号和已绑定手机号获取重置码 |

邮件使用 `email.smtp`。端口 465 通常开启 `use_tls`，端口 587 通常开启 `use_starttls`，二者只能开启一项。需要授权码的邮箱请将授权码填入 `password`。发件人 `from` 留空时使用 `username`。验证码无需开启 IMAP。

短信使用 `sms.provider: twilio`，配置 `account_sid`、`auth_token` 和支持短信的发件号码 `from`。号码按国际格式填写并加引号，例如 `"+12025550123"`。个人注册使用大陆手机号，系统发送时补上 `+86`。

开启认证后，服务在监听端口前验证 SMTP 连接、身份和发件人，或查询 Twilio 账号状态及发件号码的短信能力。检查失败时停止启动。自检不投递消息，正式上线前请用目标地区的测试账号确认实际收件。请勿将真实凭据提交到版本库。

验证码限对应账号、接收地址和用途使用一次，5 分钟过期，输错 5 次作废。同一接收地址每 60 秒可申请一次，每个 IP 每小时最多申请 20 次。注册和找回密码使用不同验证码。重置密码后，旧访问令牌和续签令牌失效。

`auth.use` 仍控制缓存。单进程可使用 `local`，多进程或多实例需使用共享的 `redis` 和相同的 `auth.keyPrefix`。发送、启动检查和验证码校验封装在 `pkg/notify`，可用 `notify.Open` 按配置初始化，也可用 `notify.New` 接入实现了 `notify.Sender` 的其他服务。

#### 参与贡献

1.  Fork 本仓库
2.  新建 Feat_xxx 分支
3.  提交代码
4.  新建 Pull Request


#### 特技

1.  使用 Readme\_XXX.md 来支持不同的语言，例如 Readme\_en.md, Readme\_zh.md
2.  Gitee 官方博客 [blog.gitee.com](https://blog.gitee.com)
3.  你可以 [https://gitee.com/explore](https://gitee.com/explore) 这个地址来了解 Gitee 上的优秀开源项目
4.  [GVP](https://gitee.com/gvp) 全称是 Gitee 最有价值开源项目，是综合评定出的优秀开源项目
5.  Gitee 官方提供的使用手册 [https://gitee.com/help](https://gitee.com/help)
6.  Gitee 封面人物是一档用来展示 Gitee 会员风采的栏目 [https://gitee.com/gitee-stars/](https://gitee.com/gitee-stars/)
