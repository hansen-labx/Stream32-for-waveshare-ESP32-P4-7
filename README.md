<div align="center">
  <img src="https://raw.githubusercontent.com/FadyFaheem/Stream32/main/assets/logo.png" alt="Stream32 logo" width="260">

  <h1>Stream32 for waveshare ESP32-P4 7</h1>

  <p>源自 Stream32 的板级改造版本，为微雪 ESP32-P4-WIFI6-Touch-LCD-7B 增加支持。</p>

  <p>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-F5A623.svg" alt="MIT License"></a>
    <a href="https://github.com/hansen-labx/Stream32-for-waveshare-ESP32-P4-7/releases/latest"><img src="https://img.shields.io/badge/download-Releases-37D6A8.svg" alt="Latest release"></a>
    <a href="https://github.com/FadyFaheem/Stream32"><img src="https://img.shields.io/badge/upstream-FadyFaheem%2FStream32-blue.svg" alt="Upstream project"></a>
    <a href="#"><img src="https://img.shields.io/badge/ESP--IDF-v5.5.6-4C9A2A.svg" alt="ESP-IDF version"></a>
    <a href="#"><img src="https://img.shields.io/badge/board-ESP32--P4-orange.svg" alt="Board"></a>
  </p>
</div>

> [!TIP]
> **只想下载安装？** 不用看源码，直接去
> **[Releases](https://github.com/hansen-labx/Stream32-for-waveshare-ESP32-P4-7/releases/latest)** 下载对应系统的 App 与板子固件，
> 步骤见 [下载与安装](#下载与安装普通用户看这里)。

> [!IMPORTANT]
> **本项目源自 [FadyFaheem/Stream32](https://github.com/FadyFaheem/Stream32)（MIT 协议），并非原创。**
> 本仓库只做一件事：让 Stream32 能跑在官方未支持的**微雪 ESP32-P4-WIFI6-Touch-LCD-7B / 7B-C** 上。
> 协议、桌面端、多板卡架构等全部上游成果归原作者所有；本文档只记录改造内容。

> [!NOTE]
> **关于另一个仓库地址。** 本项目有两个远端：
> - **GitHub（主）** `hansen-labx/Stream32-for-waveshare-ESP32-P4-7` —— 开发、Release、更新通道都在这里
> - **Gitea（个人备份）** ``
>
> 从 Gitea 看代码请以 GitHub 的 Releases 为准（Gitea 侧的服务器限制单次上传 50 MB，装不下 App 安装包）。

## 为什么有这个仓库

上游 Stream32 支持四款成品触摸屏，而这四款之外的板子刷不了——桌面端靠 `boardId` 握手识别设备，固件侧还依赖每块板自己的 BSP。手上有的是微雪这块 7 寸 ESP32-P4 板，于是补一份板级 profile。

它和官方支持的 Elecrow CrowPanel 10.1" 是**同芯片、同分辨率、同 MIPI 屏**，但屏初始化序列、触摸与背光 BSP、Flash 容量与分区表、串口桥芯片都不同，因此不能直接刷 Elecrow 的固件。

## 项目状态

> [!NOTE]
> 本改造已在实机跑通：编译、启动、屏幕显示（含全量汉字）、触摸输入、布局下发与按键回报均验证通过。
> 桌面端已中文化（运行时翻译层）并重做了界面，社区 deck 已改为跨板可装。
> **每个 Release 同时提供三平台 App 与本板固件镜像**，见下方[下载与安装](#下载与安装普通用户看这里)。

## 2.0 做了什么

### 换了外壳，体积降到约 1/18

原来用 Electron 做外壳，光运行时就有 168 MB，整个安装目录 275 MB。而配置界面本来就是普通网页——它只通过 `window.stream32` 这一个对象跟原生打交道。

所以把外壳换成 Go 写的单文件程序：

| | 1.x（Electron） | 2.0（Go） |
| --- | --- | --- |
| 安装后占用 | 275 MB | **约 14 MB** |
| 进程数 | 6~8 个 | **1 个** |
| Windows / macOS / Linux | 三套产物各 90~110 MB | **同一份源码编译，各约 14 MB** |
| 启动到能用 | 3~5 秒 | 1 秒内 |

外壳只负责三件事：起一个只监听本机的 HTTP 服务、把配置页发给浏览器、在托盘放个图标。**串口不经过它**——浏览器原生支持 Web Serial，配置页直接和板子通信，所以不需要任何驱动或权限处理。

双击托盘图标，或右键选「打开配置」，就会在默认浏览器里打开配置页。Chrome、Edge、Firefox 都行。

### 兼容旧配置

外壳换掉了，但数据格式没动：`%APPDATA%\stream32-desktop\decks.json` 和 `settings.json` 与 1.x 完全一致。升级后之前编排的页面、按键、设备昵称都还在，不用重配。

### 界面重做

- 按键网格原来固定 48vh 高、网格居中，左右各空出 300 多像素；现在撑满可用高度，1024×600 的屏能吃满
- 按键文字原来固定 0.68rem + 单行省略，10 列时格子只有 40px，文字被挤出圆角；现在字号跟着格子缩放（`cqi` 单位），最多折两行
- 配色从琥珀换成青绿，卡片、按钮、焦点环、滚动条统一重画

### 固件瘦身

- 编译选项从「按速度优化」改为「按体积优化」，断言去掉文件行号文本
- LVGL 自带 Montserrat 字体只保留 20px（界面文字全部走内嵌中文字体，其余字号没有地方会用到）
- 日志级别从 INFO 降到 WARN

镜像从 3.77 MB 降到 3.59 MB。这块板 app 分区有 21 MB，体积不是瓶颈，所以**没有为了省几百 KB 去砍功能**。

### 还没做的

- **Wi-Fi 连板子**。这块板的 Wi-Fi 6 来自板载的 ESP32-C6（通过 SDIO 连 P4），P4 自己没有射频。要走通需要给 C6 单独写固件做网络协处理器，工作量比这次重构还大，暂时没做。目前连板子仍然走 USB。
- **macOS / Linux 的托盘**。跨平台托盘要各自的 GUI 框架，为了保持单文件零依赖，非 Windows 平台目前是后台常驻 + 浏览器书签访问。
- **非 Windows 的快捷键与文本输入**。需要各平台的输入注入机制，目前只有 Windows 实现了，其他平台用「启动程序 / 打开网址」不受影响。

## 故障判别（刷完黑屏先看这里）

刷完固件后屏幕不亮，绝大多数是下面四种之一，按这个顺序查：

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| 完全黑屏，触摸有反应 | **背光没点亮**（LEDC duty 初始为 0） | 通常按一下 RESET 即可；本仓库固件已修此问题，若仍出现说明刷的是旧镜像 |
| 完全黑屏，触摸无反应 | 固件没跑起来 | 用串口工具连 COM6（115200）看启动日志。若反复出现 `CHIP_LP_WDT_RESET`，是 **IDF 版本不对**（必须 ≥5.5） |
| 有画面但上下颠倒 | 屏幕方向 | 本仓库固件已用 LVGL + PPA 旋转修正；旧镜像需要重刷 |
| App 能连上但屏幕没反应 | 布局没同步 | 在 App 里随便改一个按键触发同步，或点「重新连接 Stream32 屏幕」 |

排查串口用的最小命令：

```bash
python -m serial.tools.miniterm COM6 115200
```

正常启动日志长这样：

```
I (927) ESP32_P4_EV: Display initialized
I (931) LVGL: Setting PPA context for SW rotation
I (945) ESP32_P4_EV: Setting LCD backlight: 100%
I (959) main_task: Returned from app_main()
```

## 与上游的差异一览

| 方面 | 上游 Stream32 | 本仓库 |
| --- | --- | --- |
| 支持板卡 | 4 款 | 4 款 + 微雪 ESP32-P4 7B |
| 界面语言 | 仅英文 | 英文 + 简体中文，可下拉切换 |
| 板上文字 | 仅拉丁字符 | **全量汉字 20992 字**（20px） |
| 社区 deck | 仅限同板卡 | **跨板可装**，只按 deck 定义的格子铺 |
| Flash 利用 | 16 MB / 32 MB | **32 MB 全部用上** |
| 桌面外壳 | Electron（275 MB） | **Go 单文件（约 14 MB）**，三平台同源 |

## 下载与安装（普通用户看这里）

到 [Releases](https://github.com/hansen-labx/Stream32-for-waveshare-ESP32-P4-7/releases/latest) 下载两个东西：**一个对应你系统的 App**，和**一个板子固件**。

### 第一步：下载对应系统的 App

| 你的系统 | 下载这个文件 | 体积 |
| --- | --- | --- |
| **Windows** | `Stream32-windows-x64.exe` | 约 14 MB |
| **macOS（Intel）** | `Stream32-macos-x64` | 约 14 MB |
| **macOS（Apple 芯片）** | `Stream32-macos-arm64` | 约 13 MB |
| **Linux** | `Stream32-linux-x64` | 约 14 MB |

**没有安装程序，就是一个可执行文件。** 下载后：

- **Windows**：放到任意目录，双击即可。程序常驻托盘，双击托盘图标打开配置页。
- **macOS**：`chmod +x Stream32-macos-arm64` 后双击。首次运行会被 Gatekeeper 拦住，右键 →「打开」，或到「系统设置 → 隐私与安全性」放行。
- **Linux**：`chmod +x Stream32-linux-x64 && ./Stream32-linux-x64`。程序会打印配置页地址，用浏览器打开即可。

> [!IMPORTANT]
> **配置界面在浏览器里，不在独立窗口里。** 这样串口才能用——浏览器原生支持 Web Serial，网页可以直接和板子通信。
> 需要 Chrome / Edge / Firefox 等支持 Web Serial 的浏览器（Chrome 89+、Edge 89+）。

装好后先别急着打开，先把板子固件刷进去。

### 第二步：下载并刷写板子固件

在同一个 Release 页面下载固件：

```
waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin
```

用 **USB 数据线**（不是只能充电的线）连接板子上标着 **USB TO UART** 的 Type-C 口，然后二选一：

**方式 A：用 App 刷（推荐）**

打开 App → 左侧 **刷写板卡** → 选 `ESP32-P4-WIFI6-Touch-LCD-7B` → 勾选「我已确认板卡丝印与以下一致」→ **刷写 Stream32 固件**。

**方式 B：用命令行刷**

```bash
pip install esptool
esptool.py --chip esp32p4 --port COM6 --baud 921600 write_flash 0x0 waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin
```

> [!IMPORTANT]
> 镜像从 **`0x0`** 整片写入，**不要**只写 `0x10000`。这个镜像是合并镜像（bootloader + 分区表 + 应用），偏移写错板子起不来。
>
> 刷完屏幕应亮起并显示 Stream32 界面。若黑屏：先按一下板上 **RESET**；仍不亮则断电重连（详见下方「故障判别」）。

### 第三步：配置你的按键

1. 打开 App，左侧 **设备**，连接 `Stream32 Waveshare 7B`（USB 高速口，同步图标快得多）或 `COM6`
2. 左侧 **按键面板**，点 `+ 页面` 加页，点网格空格加键
3. 右侧编辑器里给按键绑动作：启动程序、发快捷键、输入文本、打开网址、多步动作……
4. 改完自动保存并同步，板子屏幕立刻变

界面语言在左下角「语言」下拉框切换（English / 简体中文）。

## 从源码构建（开发者看这里）

### 固件

1. **准备环境。** 安装 **ESP-IDF 5.5.x**（本项目用 5.5.6 验证），IDF 5.4.x 无法在这块板上启动。
2. **编译固件。** 进入 `boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware` 执行 `idf.py build`。
3. **烧录。** 通过标着 **USB TO UART** 的 Type-C 口（CH343 桥）烧录，本项目实测为 `COM6`。

### 桌面端

```powershell
cd desktop
npm ci
npm start
```

打包安装包：

```powershell
cd desktop
npm run dist -- --win --x64
```

### 外壳（Go）

```bash
cd desktop/shell-go
go run ./tools all      # 交叉编译三平台，产物在 dist/
go run ./tools build    # 只编当前平台
```

构建脚本会先把 `desktop/src/renderer` 复制到 `shell-go/web/`，再编译——
配置页是嵌进可执行文件里的，不需要额外文件。

## 发布新版本

推一个形如 `v2.0.0` 的 tag 即可，`.github/workflows/release.yml` 会：

1. 校验 tag 与版本号一致
2. 用 Go 交叉编译三平台外壳
3. 用 ESP-IDF 编译板子固件并合并成单一镜像
4. 把全部产物发布到同一个 Release

```bash
# 改完版本号后
git tag v2.1.0
git push github v2.1.0
```

## 支持的硬件

| 板卡 | 屏幕 | Deck 规模 | 说明 |
| --- | --- | --- | --- |
| 微雪 `ESP32-P4-WIFI6-Touch-LCD-7B` | 1024x600, 7" | 最多 40 键/页，8 页 | **本次新增**；EK79007 + GT911，需 IDF 5.5.x |

上游原本支持的其余四款（微雪 S3 4 寸 Rev 3/Rev 4、S3 4.3B、Elecrow CrowPanel 10.1"、ESP32-2432S028R）的 profile 仍保留在 `boards/` 下。

## 改造内容

板级改造集中在新增的板级目录，上游共享组件 `stream32_deck` 未做任何修改：

```
boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/
├── board.json                 板卡描述、USB 过滤、deck 上限
├── README.md                  本板移植说明
└── firmware/
    ├── CMakeLists.txt         指向共享组件 ../../common/components
    ├── partitions.csv         32MB Flash 分区表
    ├── sdkconfig.defaults     关键配置
    ├── main/
    │   └── main.c             传输层：UART0 + USB CDC 双链路
    ├── tools/
    │   └── make-cjk-font.js   生成全量汉字字库
    └── components/waveshare_bsp/
        ├── esp32_p4_wifi6_touch_lcd_7b.c   内嵌微雪官方 BSP v2.0.0（含修改）
        ├── stream32_bsp_adapter.c          新增：BSP 接口桥接层
        ├── fonts/font_sc_20.c              生成的全量汉字字库（18.5 MB）
        └── include/bsp/*.h
```

桌面端的三处改动（都不侵入上游业务逻辑，便于跟进上游升级）：

```
desktop/
├── src/renderer/i18n.js             运行时 DOM 翻译引擎
├── src/renderer/locales/zh-Hans.js  简体中文语言包（约 195 条）
├── src/settings.js                  新增 language 持久化
├── src/deck-store.js                社区 deck 跨板导入
└── tools/hoist-electron-deps.js     补齐 Electron 主进程的传递依赖
```

### 一、骨架取自 Elecrow P4 profile

两者同为 ESP32-P4、同为 UART + USB CDC 双传输、同样 40 键上限，改动面最小。

### 二、内嵌微雪 BSP v2.0.0，而不是最新的 v3.x

这是本项目最关键的一次选型：

| 版本 | 依赖 | 能否直接用 |
| --- | --- | --- |
| v1.x / **v2.0.0** | `esp_lvgl_port ^2`，IDF ≥ 5.3 | 可以，与 Stream32 共享组件同一套 LVGL 抽象 |
| v3.x | `esp_lvgl_adapter` + LVGL 9.5，IDF ≥ 5.5 | 不可以，不是同一套接口 |

Stream32 的共享组件是按 `esp_lvgl_port` 写的，因此这里内嵌 v2.0.0 源码。

### 三、新增适配层 `stream32_bsp_adapter.c`

共享组件通过一组固定的 BSP 契约访问硬件，微雪 BSP 的函数名与语义并不一致，故加一层薄桥接，实现锁、息屏、亮度、反色、旋转、翻转、原始触摸与校准等接口。

息屏策略与 Elecrow 保持一致：只关背光，保留 DSI 视频流与触摸轮询，避免面板无法恢复。GT911 是电容屏、直接上报屏幕坐标，因此原始触摸采样与校准接口按「不支持」返回。

### 四、屏幕方向与黑屏（本项目踩得最深的一段）

这一段先后遇到**两个独立的坑**，而且叠在一起，很容易误判。

#### 坑一：画面上下颠倒，但触摸是准的

**现象。** 刷完固件画面上下颠倒，触摸位置却完全正确。

**为什么改 mirror 配置无效。** 触摸走的是 `bsp_touch_new()` 里的 `tp_cfg.flags`，改它立刻生效；而显示侧改 `rotation.mirror_*` 要过两道关，都不通：

- 微雪 BSP 开启了 `sw_rotate`，`esp_lvgl_port` 在 `sw_rotate` 为真时会**直接跳过**应用 `rotation.mirror_*`（`lvgl_port_disp_rotation_update()` 提前 return）；
- 更根本的是，这块 EK79007 工作在 MIPI-DSI **video mode**：面板被持续灌入像素流，**改 MADCTL 镜像位不改变扫描输出**。实测把 MADCTL 的 4 种 SHLR/UPDN 组合（0x00/0x01/0x02/0x03）全部下发一遍，画面纹丝不动，彻底确认这条路走不通。

（附带一个易错点：EK79007 的 MADCTL 默认值就是 `0x01`，即 SHLR 已置位、UPDN 为 0。所以把 `mirror_y` 设成 false 算出来仍是 `0x01`，等于什么都没改——这也是前面几轮“改了没反应”的原因。）

**最终方案。** 只能用**软件/硬件旋转**，在 flush 流程里把画面转过去：

```c
lv_display_set_rotation(disp, LV_DISPLAY_ROTATION_180);
```

LVGL 会在 `indev_pointer_proc()` 中按显示旋转自动变换触摸坐标，因此画面与触摸**天然同步**，GT911 保持厂家原始配置即可。

同时打开 P4 的 **PPA 图形加速**，让旋转走硬件而不是纯软件：

```ini
CONFIG_LVGL_PORT_ENABLE_PPA=y
```

日志里会看到 `LVGL: Setting PPA context for SW rotation`，即表示已启用。

> [!WARNING]
> 这个调用**必须持 LVGL 锁**。最初把它放在 `bsp_display_lcd_init()` 里，此时 `lvgl_port_init()` 已经启动了 LVGL 任务，结果是主任务与 LVGL 任务死锁、5 秒后被看门狗打死（`task_wdt: IDLE0 ... CPU 0: main`）。正确做法是在显示栈（面板、缓冲、触摸）全部建立后，于 `bsp_display_start_with_config()` 中持锁应用。

#### 坑二：整个屏幕全黑，但触摸有反应

**现象。** 画面全黑，串口却能正常收到 `press`/`touch` 事件。

**原因。** 不是旋转，也不是烧录失败——是**背光从来没被打开**。`bsp_display_start_with_config()` 只做了 `bsp_display_brightness_init()`，它把 LEDC duty 初始化为 0；面板照常在扫出有效画面，只是背光为零，所以看起来是全黑。微雪官方例程在 `bsp_display_start()` 之后都要额外调一次 `bsp_display_backlight_on()`，本项目漏了这一步。

**修复。** 在显示栈建立完成后补上：

```c
bsp_display_backlight_on();   /* 否则 LEDC duty=0，黑屏但触摸正常 */
```

#### 结论

两个坑的判别方法很简单：

| 现象 | 结论 |
| --- | --- |
| 画面有内容但方向反，触摸准 | 方向问题 → 软件/PPA 旋转 |
| 完全黑屏，触摸有反应 | 背光问题 → 补 `backlight_on()` |
| 完全黑屏，触摸无反应 | 固件没跑起来（看串口启动日志） |

### 五、分区表：32 MB Flash 全部用上

```
# Name,   Type, SubType, Offset,   Size
factory,  app,  factory, 0x10000,   0x1500000   # 21 MB 应用（含全量汉字字库）
nvs,      data, nvs,     0x1510000, 64K         # 放在 app 之后
deck,     data, 0x40,    0x1520000, 0xAE0000    # 10.9 MB 图库
# 止于 0x2000000 = 32 MB
```

原厂只用到 16 MB，一半 Flash 是空闲的。本板把 app 扩到 21 MB 装全量汉字字库，剩余空间用于图库。

`nvs` 特意放在 app 之后：发布固件是从 `0x0` 整片写入的原始镜像，会把 app 以下的内容（含空隙）全部重写。若 `nvs` 仍在默认的 `0x9000`，每次刷机都会丢掉已保存的显示设置。

### 六、中文显示：全量汉字字库

板子上的按键标签需要中文字形，而 LVGL 自带的 Montserrat 只有拉丁字符，中文会渲染成方块。

**字体选型。** 用 **Noto Sans SC（思源黑体）**，SIL OFL-1.1 协议，可自由嵌入与随产品分发，是微软雅黑的开源等价物。**不使用 SimSun / 微软雅黑等商业字体**——它们不允许随固件分发。

**字符范围与体积。** 全量 CJK 基本区实测：

| 方案 | 体积 | 是否可用 |
| --- | --- | --- |
| 16px 4bpp 压缩 | 14.6 MB | — |
| **20px 4bpp 压缩** | **18.5 MB** | **采用** |
| 28px 4bpp 压缩 | 27.9 MB | 单字号就接近上限 |
| 三字号合计 | 61 MB | 超出 32 MB Flash |

**只能保留一个字号**：32 MB Flash 装不下第二个。选 20px 是因为它正是 LVGL 主题默认字体的字号（`LV_FONT_DEFAULT` 走 Montserrat 14，但界面与按键标签实际用 20）。

**接入方式。** 不改共享组件，只在 BSP 里把主题字体换掉：

```c
lv_theme_default_init(disp,
    lv_palette_main(LV_PALETTE_BLUE),
    lv_palette_main(LV_PALETTE_RED),
    LV_THEME_DEFAULT_DARK,
    &font_sc_20);   /* 必须是生成的中文字体 */
```

`lv_theme_default_init()` 可以重复调用，传入不同字体会重建全部主题样式，所以不需要动 `stream32_deck`。这个调用同样**必须持 LVGL 锁**。

**两个必须的配置：**

```ini
CONFIG_LV_FONT_FMT_TXT_LARGE=y   # 2 万字形超出默认 20 位索引上限，否则编译报 Too large font or glyphs
```

```c
/* 生成出来的 .c 没有 extern "C" 保护，而 LVGL 是 C++ 编译的 */
LV_FONT_DECLARE(font_sc_20);
```

**生成工具** `firmware/tools/make-cjk-font.js`：用 Node 直接调 `lv_font_conv` 的 API，**不要用命令行**——Windows 的 CMD/PowerShell 传汉字会把 UTF-8 打成 GBK，生成的字体里汉字全是乱码（本项目实际踩过）。另外 `lv_font_conv` 的 range 是**扁平三元组** `[start, end, mapped_start]`，写成 `{from, to}` 会被静默忽略、只生成 ASCII。

要覆盖 CJK 扩展区（0x3400-0x4DBF，6582 字）时可在此脚本的 `FULL_RANGES` 里加一段，21 MB 分区尚有余量。

### 七、关键 sdkconfig

```ini
CONFIG_IDF_TARGET="esp32p4"
CONFIG_ESP32P4_REV_MIN_300=y      # 芯片为 rev v3.2，必须开
CONFIG_ESPTOOLPY_FLASHSIZE_32MB=y
CONFIG_ESPTOOLPY_FLASHMODE_QIO=y
CONFIG_ESP_CONSOLE_NONE=y         # UART0 要留给协议，不能有 console 抢占
CONFIG_TINYUSB_CDC_ENABLED=y      # USB 2.0 口做高速同步链路
CONFIG_SPIRAM=y
CONFIG_SPIRAM_MODE_HEX=y
CONFIG_SPIRAM_SPEED_200M=y
CONFIG_STREAM32_DECK_MAX_KEYS=40  # 1024x600，每页最多 40 键
CONFIG_LVGL_PORT_ENABLE_PPA=y     # 用 P4 的 PPA 硬件做屏幕旋转
```

### 八、双传输链路

- **UART0**：TX/RX = GPIO37/GPIO38 → CH343 桥 → `COM6`，固定 115200，跑 Stream32 JSON 协议
- **USB 2.0 HS**：作为 CDC-ACM 链路，设备名 `Stream32 Waveshare 7B`，串口序号取自 MAC，用于快速同步图库

两条链路共用同一 `deviceId`，桌面端会自动保留更快的那条。

## 两个环境前提

### ESP-IDF 必须 ≥ 5.5

**IDF 5.4.x 无法在这块板上启动**：刷进去后会在 `pmu_param: hp_cali_dbias` 处反复 `CHIP_LP_WDT_RESET`，没有任何应用日志。

已做对照验证：连官方最小 `hello_world` 用 5.4.5 编译烧录也是同样的复位循环；而原厂固件内记录的版本是 **v5.5.6**。换用 IDF 5.5.6 后一次点亮。本仓库 `main/idf_component.yml` 已相应声明 `idf: ">=5.5,<5.6"`。

### Windows 下工程路径不要含中文

若工程路径含中文，gcc 响应文件里的 `-I` 会带上非 ASCII 字符，编译报：

```
fatal error: sdkconfig.h: No such file or directory
```

规避办法是把工程**物理复制到纯 ASCII 路径**再编译；另外 kconfgen 阶段需要设置 `PYTHONUTF8=1`。PowerShell 脚本内不要写中文字面量（Windows PowerShell 5.1 按 GBK 读取 `.ps1` 会乱码），改用 `$PSScriptRoot` 拼路径。

## 编译与烧录

```sh
# 1. 确认版本（应为 v5.5.x）
idf.py --version

# 2. 进入板级固件目录（建议放在纯 ASCII 路径下）
cd boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware

# 3. 编译
idf.py build
```

生成从 `0x0` 整片写入的合并镜像：

```sh
python -m esptool --chip esp32p4 merge_bin -o out.bin \
  0x2000 build/bootloader/bootloader.bin \
  0x8000 build/partition_table/partition-table.bin \
  0x10000 build/stream32_waveshare_esp32_p4_wifi6_touch_lcd_7b.bin
```

烧录：

```sh
python -m esptool --chip esp32p4 --port COM6 --baud 921600 write_flash 0x0 out.bin
```

若进不了下载模式：按住 **BOOT** 再上电或复位，然后烧录。

## 桌面端

上游桌面端（`desktop/`）从 GitHub Releases 拉取板卡目录，其中没有这块自定义板，因此设备列表里不会出现它。

为此新增 `boards/tools/make-local-catalog.js`，可从 `board.json` 与编译产物生成一份 released 格式的本地 `catalog-v1.json`（含正确的镜像大小与 SHA-256）。

桌面端仅在**源码运行模式**（未打包）下接受环境变量覆盖。仓库根目录提供一键启动脚本 `启动Stream32.cmd`，双击即可，它会自动：

1. 在 `%LOCALAPPDATA%\Stream32Runtime` 准备一份 ASCII 路径的运行副本（`desktop\` 与 `assets\` 同级）
2. 在 8000 端口起本地 catalog 服务
3. 设置 `STREAM32_BOARD_CATALOG_URL` / `STREAM32_BOARD_ASSET_BASE_URL`
4. 启动 Electron 桌面端

> [!IMPORTANT]
> **运行副本不是多余步骤。** Electron 的应用目录含非 ASCII 字符时会直接崩溃（退出码 `0x80000003`），而本工程路径含中文。脚本把源码镜像到纯 ASCII 路径再启动；`node_modules` 只在首次复制，之后复用。

### 界面语言

界面支持 English / 简体中文，在侧边栏导航下方的「语言」下拉框切换，选择存在 `settings.json`。

实现方式是**运行时 DOM 翻译**（`desktop/src/renderer/i18n.js`），不改上游任何模板：

- 词典以英文原文为 key，查不到就原样显示英文，所以上游升级新增文案只会显示英文、不会报错
- `MutationObserver` 覆盖 JS 动态生成的文案
- 每处文本的英文原文被缓存，切回英文时按缓存还原，不依赖重载页面
- 新增词条或新增语言见 `desktop/I18N.md`

### 社区 deck 跨板安装

上游会校验社区 deck 的 `boardId` 与本板一致，不一致就把安装按钮置灰。本仓库移除了该限制：所有 deck 均可安装，安装时

- 把 profile 的 `boardId` 改写为目标板
- 清空 `keyPx` 缓存（尺寸由板子 `layout-ack` 回报）
- **页面保留 deck 自己定义的 `rows × cols` 与按键，其余格子空置**，不会拉伸铺满

前提是网格上限一致（≤10×10、≤40 键、≤8 页），本板满足。

### 首次安装

```powershell
cd desktop
pnpm install
node node_modules\electron\install.js     # 下载 Electron 运行时（被忽略构建脚本跳过）
node tools\hoist-electron-deps.js         # 补齐 Electron 主进程需要的传递依赖
```

### 手动启动（等价于脚本）

```powershell
# 终端 1：暴露 boards/dist/
cd boards/dist
python -m http.server 8000 --bind 127.0.0.1

# 终端 2：从 ASCII 运行目录启动 App
$env:STREAM32_BOARD_CATALOG_URL = 'http://127.0.0.1:8000/catalog-v1.json'
$env:STREAM32_BOARD_ASSET_BASE_URL = 'http://127.0.0.1:8000/'
& "$env:LOCALAPPDATA\Stream32Runtime\desktop\node_modules\electron\dist\electron.exe" `
    .  # 工作目录设为 ...\Stream32Runtime\desktop
```

### 桌面端在这台机器上踩过的四个坑

桌面端能跑起来比固件更费周折，四个问题都定位到根因，记录备查：

| 现象 | 根因 | 处理 |
| --- | --- | --- |
| 无窗口，退出码 `0x80000003` | **Electron 43 要求 Windows 10 22H2（build 19045+）**，本机是 LTSC 2021 / 21H2 / build 19044，Chromium 直接访问冲突崩溃 | 降到 **Electron 28.3.3**（升至 28 才有，且仍自带 `net.fetch`，源码无需改动） |
| `Cannot read properties of undefined (reading 'getVersion')` | 环境里存在 `ELECTRON_RUN_AS_NODE=1`，Electron 以 Node 模式运行 | 启动前清空该变量（脚本已处理） |
| `Error: Cannot find module 'fs-extra'` | `electron-updater` 的传递依赖在 pnpm 符号链接结构下，Electron 主进程按传统规则 `require()` 找不到 | `desktop/.npmrc` 设 `node-linker=hoisted`，并用 `tools/hoist-electron-deps.js` 把 `.pnpm` 里的包提升到顶层 |
| 静默退出、无任何输出 | 桌面工程位于含中文的路径 | **工程必须放在纯 ASCII 路径**（如 `D:\s32build\desk`），与固件构建的中文路径限制同源 |

> [!NOTE]
> 前三个坑的判别要点：先看退出码。`0x80000003` 是 Electron/Chromium 层面的崩溃（平台或环境问题），不是你的代码报错；能弹出标题为 `Error` 的窗口则说明已经进入 JS，去看 stderr 的具体报错。

## 文档

| 文档 | 面向 | 内容 |
| --- | --- | --- |
| [本板移植说明](boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/README.md) | 维护者 | 本板移植细节与重建步骤 |
| [多语言实现](desktop/I18N.md) | 贡献者 | 翻译层原理、新增词条与新增语言的步骤 |
| [板级支持](boards/README.md) | 贡献者 | 固件构建、烧录行为、USB 协议 |
| [选购建议](boards/BUYING.md) | 用户 | 各板卡型号与购买注意事项 |
| [Deck 与配置](desktop/DECKS.md) | 用户 | 配置、按应用切换、编辑快捷键、多步动作 |
| [动作插件](desktop/PLUGINS.md) | 用户与作者 | 插件安装、发布与编写 |
| [板卡目录](boards/catalog.json) | 贡献者 | 板级 profile 登记表 |

## 验证结果

- IDF 5.5.6 编译通过，应用镜像 3.87 MB，21 MB 的 app 分区仍余 82%
- 启动日志：MIPI-DSI + EK79007 初始化成功，GT911 在 `0x5D` 找到
- hello 握手返回 `boardId = waveshare-esp32-p4-wifi6-touch-lcd-7b`、`firmwareVersion = 0.1.0`
- 布局下发返回 `layout-ack`（`keyPx = 180`）
- 按键与触摸事件正常回报：`{"type":"press","page":0,"index":2,"phase":"down"}`
- 背光已由固件自行点亮（`Setting LCD backlight: 100%`）
- PPA 硬件旋转生效（`LVGL: Setting PPA context for SW rotation`）
- 实机确认：画面正向、触摸落点与画面一致
- 中文显示：全量汉字生效，**生僻字与繁体实测正常**（龘靐齉 / 繁體中文 / 魑魅魍魉 等）
- 桌面端：窗口正常打开，配置目录生成，语言选择写入 `settings.json`
- 读回板子分区表确认新布局：`app 21M` / `nvs 64K @0x1510000` / `deck 11136K @0x1520000`

## 许可

- 上游项目：MIT License，见 [LICENSE](./LICENSE)
- 本仓库为内部改造版本，保留上游全部版权与许可声明
- 内嵌的微雪 BSP 源码版权归 Waveshare / Espressif 所有，许可见
  `boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware/components/waveshare_bsp/LICENSE`
