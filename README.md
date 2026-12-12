<div align="center">
  <img src="https://raw.githubusercontent.com/FadyFaheem/Stream32/main/assets/logo.png" alt="Stream32 logo" width="260">

  <h1>Stream32 for waveshare ESP32-P4 7</h1>

  <p>源自 Stream32 的板级改造版本，为微雪 ESP32-P4-WIFI6-Touch-LCD-7B 增加支持。</p>

  <p>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-F5A623.svg" alt="MIT License"></a>
    <a href="https://github.com/FadyFaheem/Stream32"><img src="https://img.shields.io/badge/upstream-FadyFaheem%2FStream32-blue.svg" alt="Upstream project"></a>
    <a href="#"><img src="https://img.shields.io/badge/ESP--IDF-v5.5.6-4C9A2A.svg" alt="ESP-IDF version"></a>
    <a href="#"><img src="https://img.shields.io/badge/board-ESP32--P4-orange.svg" alt="Board"></a>
  </p>
</div>

> [!IMPORTANT]
> **本项目源自 [FadyFaheem/Stream32](https://github.com/FadyFaheem/Stream32)（MIT 协议），并非原创。**
> 本仓库只做一件事：让 Stream32 能跑在官方未支持的**微雪 ESP32-P4-WIFI6-Touch-LCD-7B / 7B-C** 上。
> 协议、桌面端、多板卡架构等全部上游成果归原作者所有；本文档只记录改造内容。

## 为什么有这个仓库

上游 Stream32 支持四款成品触摸屏，而这四款之外的板子刷不了——桌面端靠 `boardId` 握手识别设备，固件侧还依赖每块板自己的 BSP。手上有的是微雪这块 7 寸 ESP32-P4 板，于是补一份板级 profile。

它和官方支持的 Elecrow CrowPanel 10.1" 是**同芯片、同分辨率、同 MIPI 屏**，但屏初始化序列、触摸与背光 BSP、Flash 容量与分区表、串口桥芯片都不同，因此不能直接刷 Elecrow 的固件。

## 项目状态

> [!NOTE]
> 本改造已在实机跑通：编译、启动、屏幕显示、触摸输入、布局下发与按键回报均验证通过。
> 由上游继承的桌面端、插件、社区 deck 等功能未做改动，但桌面端默认的板卡目录里没有这块板，需要本地 catalog（见下文）。

## 快速开始

1. **准备环境。** 安装 **ESP-IDF 5.5.x**（本项目用 5.5.6 验证），IDF 5.4.x 无法在这块板上启动。
2. **编译固件。** 进入 `boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware` 执行 `idf.py build`。
3. **烧录。** 通过标着 **USB TO UART** 的 Type-C 口（CH343 桥）烧录，本项目实测为 `COM6`。
4. **建 deck。** 用桌面端连上板子，编排页面与按键。

## 支持的硬件

| 板卡 | 屏幕 | Deck 规模 | 说明 |
| --- | --- | --- | --- |
| 微雪 `ESP32-P4-WIFI6-Touch-LCD-7B` | 1024x600, 7" | 最多 40 键/页，8 页 | **本次新增**；EK79007 + GT911，需 IDF 5.5.x |

上游原本支持的其余四款（微雪 S3 4 寸 Rev 3/Rev 4、S3 4.3B、Elecrow CrowPanel 10.1"、ESP32-2432S028R）的 profile 仍保留在 `boards/` 下。

## 改造内容

改造全部集中在新增的板级目录，上游共享组件 `stream32_deck` 未做任何修改：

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
    └── components/waveshare_bsp/
        ├── esp32_p4_wifi6_touch_lcd_7b.c   内嵌微雪官方 BSP v2.0.0（含修改）
        ├── stream32_bsp_adapter.c          新增：BSP 接口桥接层
        └── include/bsp/*.h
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

### 四、屏幕上下颠倒及其修复

这是本项目踩得最深的一个坑，值得单独记一笔。

**现象。** 刷完固件画面上下颠倒，但触摸位置是准的。

**为什么两次修改都无效。** 前两次尝试改的是显示与触摸的 `mirror_*` 配置，触摸立刻生效、画面纹丝不动。原因有两层：

- 微雪 BSP 开启了 `sw_rotate`，而 `esp_lvgl_port` 在 `sw_rotate` 为真时会**直接跳过**应用 `rotation.mirror_*`（`lvgl_port_disp_rotation_update()` 提前 return），所以显示侧的 mirror 配置根本没被执行；
- 更要紧的是，这块 EK79007 工作在 MIPI-DSI **video mode**，面板被持续灌入像素流，**改 MADCTL 镜像位不会改变扫描输出的画面**，只影响写入路径。

触摸走的是另一条独立路径（`bsp_touch_new()` 里的 `tp_cfg.flags`），所以它一直是生效的——这正是「触摸对、显示不对」的来源。

**最终方案。** 改用 **LVGL 软件旋转**，绕开 video mode 的限制：

```c
lv_display_set_rotation(disp, LV_DISPLAY_ROTATION_180);
```

LVGL 在 `indev_pointer_proc()` 中会按显示旋转自动变换触摸坐标，因此画面与触摸**天然保持同步**，无需再动 GT911 的标志位。

> [!WARNING]
> 这个调用**必须持 LVGL 锁**。最初把它放在 `bsp_display_lcd_init()` 里，此时 `lvgl_port_init()` 已经启动了 LVGL 任务，结果是主任务与 LVGL 任务死锁、5 秒后被看门狗打死，表现为「显示初始化成功后黑屏」。现在的做法是在显示栈（面板、缓冲、触摸）全部建立后，于 `bsp_display_start_with_config()` 中持锁应用。

旋转角度做成了运行时可切换，因此调角度不必重刷：

```json
{"type":"display","awake":true,"rotation":180}
```

`rotation` 取 0 / 90 / 180 / 270。当前默认 180。

### 五、分区表按 32 MB Flash 重做

```
# Name,   Type, SubType, Offset,   Size
factory,  app,  factory, 0x10000,  0x400000   # 4 MB 应用
nvs,      data, nvs,     0x410000, 64K        # 放在 app 之后
deck,     data, 0x40,    0x420000, 0xBE0000   # 约 12 MB 图库
```

`nvs` 特意放在 app 之后：发布固件是从 `0x0` 整片写入的原始镜像，会把 app 以下的内容（含空隙）全部重写。若 `nvs` 仍在默认的 `0x9000`，每次刷机都会丢掉已保存的显示设置。

### 六、关键 sdkconfig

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
```

### 七、双传输链路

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

桌面端仅在**源码运行模式**（未打包）下接受环境变量覆盖：

```powershell
$env:STREAM32_BOARD_CATALOG_URL = 'http://127.0.0.1:8000/catalog-v1.json'
$env:STREAM32_BOARD_ASSET_BASE_URL = 'http://127.0.0.1:8000/'
npm start
```

把 `boards/dist/` 用任意静态服务暴露在该地址即可。

## 文档

| 文档 | 面向 | 内容 |
| --- | --- | --- |
| [本板移植说明](boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/README.md) | 维护者 | 本板移植细节与重建步骤 |
| [板级支持](boards/README.md) | 贡献者 | 固件构建、烧录行为、USB 协议 |
| [选购建议](boards/BUYING.md) | 用户 | 各板卡型号与购买注意事项 |
| [Deck 与配置](desktop/DECKS.md) | 用户 | 配置、按应用切换、编辑快捷键、多步动作 |
| [动作插件](desktop/PLUGINS.md) | 用户与作者 | 插件安装、发布与编写 |
| [板卡目录](boards/catalog.json) | 贡献者 | 板级 profile 登记表 |

## 验证结果

- IDF 5.5.6 编译通过，应用分区占用约 81%
- 启动日志：MIPI-DSI + EK79007 初始化成功，GT911 在 `0x5D` 找到
- hello 握手返回 `boardId = waveshare-esp32-p4-wifi6-touch-lcd-7b`、`firmwareVersion = 0.1.0`
- 布局下发返回 `layout-ack`（`keyPx = 180`）
- 按键与触摸事件正常回报：`{"type":"press","page":0,"index":2,"phase":"down"}`
- 屏幕方向修复后画面与触摸一致

## 许可

- 上游项目：MIT License，见 [LICENSE](./LICENSE)
- 本仓库为内部改造版本，保留上游全部版权与许可声明
- 内嵌的微雪 BSP 源码版权归 Waveshare / Espressif 所有，许可见
  `boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware/components/waveshare_bsp/LICENSE`
