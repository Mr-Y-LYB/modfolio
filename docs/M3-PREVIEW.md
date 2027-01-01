> 历史设计评审：本页记录前一轮 M3 候选，v0.1.2 已进一步改为实心九瓣加载及紧凑小窗。当前以 V012-REPORT.md 为准。

# Material Design 3 候选预览（未发布）

本轮是用户选风格的独立云端候选，仍标为 v0.1.1 的设计预览。没有修改 GitHub 已提交版本，没有发布 Release，没有构建或提供新的正式 EXE。

## 设计变化
- Material 3 启发的灰紫配色：独立定义 primary/on-primary、primary-container/on-primary-container、surface-container-low/high 等配色角色；选中导航和过滤器使用 secondary-container，每个组件按功能选取层级而非全页同色圆角卡片。
- 宽窗采用展开侧导航，小窗口改为图标与标签的窄 rail；搜索栏为单一圆角 Surface，分区以 filter chips 表达。搜索结果以 3 列可流式缩放的真实内容网格展示，详情采用图像/元数据双面板。保留 v0.1.1 现有的 30 个双色 SVG 局部交互。
- 取消无意义标语和重复入口，保持安装前须知、Key 隐私、ZIP 安装局限和官方文件下载渠道。
- 等待动画由**真实未完成的请求**驱动。短于 140ms 不弹加载；稍慢的搜索显示 M3 Expressive 启发、自绘旋转形变指示器与轻脉动骨架，详情/登录/更新/预检显示局部等待。持续 5 秒改用线性 indeterminate，测速/大包预检使用长任务线形。没有数值进度则不显示伪百分比。减少动画时保留可见静态标识、状态文字和取消入口；progressbar 具有任务名称且无虚构 aria-valuenow。导航切换、主动取消、错误或结束均清除 loader、取消计时器与请求，后端请求上下文也传播取消。

## 参考
- [Material 3 官方设计站](https://m3.material.io/)（站点正文依赖 JS；未声称完整读取其站点组件）。
- 官方 Android Developers [Material 3 ColorScheme](https://developer.android.com/reference/kotlin/androidx/compose/material3/ColorScheme)、[自适应导航](https://developer.android.com/develop/adaptive-apps/guides/build-adaptive-navigation)、[progress indicator](https://developer.android.com/develop/ui/compose/quick-guides/content/create-progress-indicator)、[LoadingIndicator](https://developer.android.com/reference/kotlin/androidx/compose/material3/LoadingIndicator.composable)：实际使用色彩语义、导航 rail、未定进度与自绘形变等待原则。不是直接复制官方组件源码或宣称完整规范认证。

## 测试证据及边界
- 使用校验一致的 0.1.1 源码及已核验 Go 编译器，运行 Go 单元、go vet、实际 Chromium 浏览器本机服务。所有图像、名称、账号、统计和更新均为明确标识的合成夹具，图像路由仅返回本地原创素材，不访问真实 N 网图片服务器。
- 假上游故意等待约 1.8 秒后成功返回，实际录制搜索、详情、登录和更新的连续帧；5 秒以上慢请求切换线性进度。取消和异常测试不显示残留等待。测试未发真实账户请求、外部下载或 Issue。
- Nexus 文件下载仍由官网浏览器完成，应用不会冒称能得到浏览器内的下载进度；本机 ZIP 预检和明确发起的测速使用真实等待状态。
- 该版本仍仅为 UI 候选，未执行 Windows 真机安装或签名。

最终验收：Go 旧功能回归与上游取消上下文测试通过；Chromium 登录、搜索、详情、预检、更新均观察到 SVG 路径形变（分别记录 11、9、8、6、10 帧）；5 秒长等切线性进度；瞬时离线响应未闪现 loading；取消按钮、切页取消、模拟 HTTP 503、减少动效、明暗切换、6 页 × 3 宽度（390/820/1280 px）、键盘导航焦点通过。指示器前景与轨道/容器对比：浅色形变 12.69:1、线性 4.89:1；深色形变 7.61:1、线性 5.37:1。动画 GIF 来自实际浏览器页面和真实延迟夹具，不是静态 UI 图上加动画。
