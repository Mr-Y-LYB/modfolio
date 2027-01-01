# Modfolio v0.1.3 · 开发预览验收

仅供个人或受邀测试。未经 Nexus 注册应用许可，不作为普通用户正式客户端分发；没有注册 SSO 或使用真实账户测试。Windows 10/11 x64 交叉构建，不声称本轮已经完成 Windows 原生真机测试。

## 实际页面导览

使用原生 modal dialog、SVG mask 与实际页面 DOM 锚点，不使用截图伪造交互。10 步：欢迎、官方登录、Key 验证、发现、游戏分区、详情与下载、作者手册、安全预检、测速、更新与反馈。可直接去连接账户；完成或跳过后在本机设置目录原子保存一个固定非秘密标记，独立于随机 localhost 端口；从连接设置可重看。键盘前后键、Tab 环与 Escape 均可操作。焦点不会让底层未确认操作意外触发。遮罩/说明位置依据窗口和锚点测量，不覆盖必要返回按钮；短窗可滚动，尊重系统减少动画，保持原有蓝白及深色主题。

连接设置将原先逐页轮转的说明改为明确三步：登录官网、进入 API Access、复制 Personal API Key 后返回验证。错误信息直接显示，成功才显示昵称。不会请求账户密码、验证码或向其他服务传送密钥；只在本程序进程内保存 Key，退出后清空。

参考 [CC Switch 的实际 OnboardingTour.tsx](https://github.com/farion1231/cc-switch/blob/main/src/components/OnboardingTour.tsx) 和 [重开导览逻辑](https://github.com/farion1231/cc-switch/blob/main/src/lib/onboardingTour.ts)：学习页面锚点聚焦、引导步骤和首次状态的体验思路，未复制其品牌、代码、插图、文本或任何资源。原有 Material 3 色彩层级和原创 30 个双色 SVG 图标交互动效保持。

## 内容和更新安全

- 依据 [Nexus 官方 GraphQL 规范](https://graphql.nexusmods.com/#definition-ModsFilter) 的 `ModsFilter.adultContent` 与 [BooleanFilterValue](https://graphql.nexusmods.com/#definition-BooleanFilterValue)，官方搜索加入 `AND adultContent={value:false,op:EQUALS}`。返回数据还需有明确 `adultContent:false`，成人/缺失标记不进入列表或下载。详情使用 [Nexus 官方 REST SDK](https://github.com/Nexus-Mods/node-nexus-api/blob/master/src/types.ts) 的 `contains_adult_content`，缺失/true 时拒绝展示。403/451 受限条目不绕过。原有官方图像域名白名单保留。
- [Nexus API 使用政策](https://help.nexusmods.com/article/114-api-acceptable-use-policy) 和 [服务条款](https://help.nexusmods.com/article/18-terms-of-service)：只用官网和正式文档接口，个人 Key 仅测试，注册应用凭据及 SSO 尚未完成。无网页爬取、会员限制绕过、第三方转发，也不提交用户秘密或数据。
- 更新仅在用户操作时访问项目官方 [GitHub Releases API](https://docs.github.com/en/rest/releases/releases)，8 秒超时、2 MiB 上限，排除草稿与非有效语义版本。开发预览明确显示预发布状态，正确比较 preview.10 和 preview.2；发布渠道可关闭预发布识别。不传 Nexus/GitHub 密钥，不执行自动安装。v0.1.2 仅识别稳定版，首次升级开发预览需手动下载。

## 回归验证

见 docs/evidence 的本版本测试记录。测试以完全合成的账号、模组及服务响应走真实应用代码路径；所有演示图片为原创像素风插画，数值仅为测试。无法测真实 Nexus 账户、下载线路或 Windows 原生界面。二进制未签名，不关闭安全保护。

- Go 单元测试、go vet 通过。专项验证有效/无效密钥、官方年龄标记 false/true/null、搜索 AND 筛选参数、开发预览/稳定版/草稿/非法版本、401/403/404/429/500、会话取消和导览标记写入。
- Chromium 实际界面：10 个步骤分别在 640×480、800×600、1280×720、1920×1080、390×640 五种逻辑窗口检查，共 50 个步骤组合；实渲 SVG 遮罩全屏、锚点、卡片及控制边界。Tab 环绕、左右箭头、Escape、跳过、完整完成、重新导览、立即连接、401 持久提示、成功状态、开发预览更新、浅/深配色、减少动画、跨端口持久化、清理旧提示均通过。
- 现有功能：搜索/详情/登录/更新/ZIP 加载及真实待处理、取消、503、超过五秒线性等待、减少动画测试通过。5 种窗口 × 6 页、3 种 DPI 模拟 × 6 页，共 48 页面布局及弹层、快速切换、无横向溢出回归通过。
- 云端编译的实际 Linux 入口使用隔离配置启动，首次导览、跳过保存、退出以及不同随机端口重开、再次导览通过，完全无外网请求。另交叉构建 Windows x64 PE32+ GUI EXE，8 尺寸图标、Modfolio 资源与 0.1.3 产品版本验证通过。
- 开发预览源码仅含项目代码/原创 SVG 与原创合成样图、合成测试和清理后的验收数据。已检查凭据、个人邮件、私有路径、会话/上传录屏等，不含真实账户数据、私钥或第三方页面资产。
