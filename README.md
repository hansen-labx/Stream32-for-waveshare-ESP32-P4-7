# Stream32 · 微雪 ESP32-P4 7 寸版（改造版）

> **本项目源自 [FadyFaheem/Stream32](https://github.com/FadyFaheem/Stream32)（MIT 协议），并非原创。**
> 本仓库是在上游基础上做的**板级适配改造**：让 Stream32 能跑在**微雪 ESP32-P4-WIFI6-Touch-LCD-7B / 7B-C**（7 寸 1024×600 MIPI-DSI 电容触摸屏）这块官方未支持的板子上。
> 上游原始代码、协议、桌面端与其余板卡的功劳都属于原作者；本仓库只记录改动。

---

## 一、改造目标

上游 Stream32 官方只支持 4 款屏：

| 板卡 | 屏幕 |
| --- | --- |
| 微雪 ESP32-S3-Touch-LCD-4（Rev 3 / Rev 4） | 480×480 |
| 微雪 ESP32-S3-Touch-LCD-4.3B | 800×480 RGB |
| Elecrow CrowPanel Advanced 10.1" ESP32-P4 | 1024×600 MIPI-DSI |
| ESP32-2432S028R（Cheap Yellow Display） | 320×240 |

本次要适配的是：

**微雪 ESP32-P4-WIFI6-Touch-LCD-7B-C（SKU 32511）**

- 主控 ESP32-P4（rev **v3.2**），板载 ESP32-C6 走 SDIO 提供 Wi-Fi 6 / BLE 5
- 7 寸 1024×600 MIPI-DSI IPS 屏，显示驱动 **EK79007**，触摸 **GT911**（电容五点）
- 32 MB Flash + 32 MB PSRAM（hex 模式）
- 带 OV5647 摄像头、ES8311 音频、双麦

它虽然和 Elecrow CrowPanel 10.1" 是**同芯片、同分辨率、同 MIPI 屏**，但屏初始化序列、触摸/背光 BSP、Flash 容量与分区表、烧录桥芯片都不同，且桌面端靠 `boardId` 握手识别，**不能直接刷上游固件**。

> 注意一个容易误判的点：上游文档里举例的「CH340K 出现在 COM6」指的是 Elecrow 板。本板实测串口桥是 **CH343（VID `1A86` / PID `55D3`）**，只是系统同样分配到了 COM6，两者不是同一块板。

---

## 二、改动清单（重点）

改造全部集中在新增的板级目录：

```
boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/
├── board.json                 # 板卡描述、USB 过滤、deck 上限、恢复说明
├── README.md                  # 本板移植说明
└── firmware/
    ├── CMakeLists.txt         # 指向共享组件 ../../common/components
    ├── partitions.csv         # 32MB Flash 分区表
    ├── sdkconfig.defaults     # 关键配置（见下文）
    ├── main/
    │   ├── main.c             # 传输层：UART0 + USB CDC 双链路
    │   ├── CMakeLists.txt
    │   └── idf_component.yml
    └── components/waveshare_bsp/
        ├── esp32_p4_wifi6_touch_lcd_7b.c   # 内嵌微雪官方 BSP v2.0.0（含修改）
        ├── stream32_bsp_adapter.c          # 新增：BSP 接口桥接层
        ├── include/bsp/*.h
        ├── Kconfig / CMakeLists.txt
        └── idf_component.yml
```

另外新增了两个小工具：

- `boards/tools/make-local-catalog.js` —— 生成桌面端可识别的本地 `catalog-v1.json`
- 在 `boards/catalog.json` 中登记本板 profile

### 1. 整体骨架：复制 Elecrow P4 profile

选它做骨架是因为同为 ESP32-P4、同为 UART + USB CDC 双传输、同样 40 键上限，改动面最小。

### 2. BSP 选型：内嵌微雪官方 BSP **v2.0.0**（关键决策）

微雪官方 BSP 有多个版本，**不能用最新的 v3.x**：

| 版本 | 依赖 | 与 Stream32 的关系 |
| --- | --- | --- |
| v1.x / **v2.0.0** | `esp_lvgl_port ^2`，IDF ≥ 5.3 | ✅ 与 Stream32 共享组件同一套 LVGL 抽象 |
| v3.x | `esp_lvgl_adapter` + LVGL 9.5，IDF ≥ 5.5 | ❌ 不是同一套，无法直接对接 |

Stream32 的共享组件 `stream32_deck` 是按 `esp_lvgl_port` 写的，所以这里内嵌 **v2.0.0** 源码，并对其做了少量修改。

### 3. 新增适配层 `stream32_bsp_adapter.c`

Stream32 的共享组件通过一组固定的 BSP 契约与板子交互，微雪 BSP 的函数名与语义不完全一致，因此新增桥接层实现以下接口：

`bsp_display_status` / `bsp_display_set_awake` / `bsp_display_set_brightness` / `bsp_display_set_invert` / `bsp_display_invert` / `bsp_display_set_rotation` / `bsp_display_rotation` / `bsp_display_set_flip` / `bsp_display_flip` / `bsp_touch_read_raw` / `bsp_touch_set_calibration`

其中：

- 息屏策略与 Elecrow 一致：只关背光，保持 DSI 视频流与触摸轮询，避免面板无法恢复
- GT911 是电容屏，直接上报屏幕坐标，因此 `bsp_touch_read_raw` 与校准接口按「不支持」返回

### 4. 修改微雪 BSP：新增 `bsp_display_get_panel()`

原 BSP 没有对外暴露 panel 句柄，适配层做颜色反转时需要它，因此在 `bsp_display_lcd_init()` 中记录句柄并新增该访问函数。

### 5. 修复屏幕上下颠倒（**本项目踩的最大坑**）

现象：刷完固件后画面上下颠倒，但触摸位置是准的。

排查结论：

- 微雪 BSP 默认把显示与触摸都配成 `mirror_x = 1, mirror_y = 1`
- 但 `esp_lvgl_port` 在 `sw_rotate = true` 时会**直接跳过**应用 `rotation.mirror_*`（见 `lvgl_port_disp_rotation_update()` 中的提前返回），而本 BSP 恰好开启 `sw_rotate`
- 触摸走的是另一条独立路径（`bsp_touch_new()` 里的 `tp_cfg.flags`），所以触摸的镜像改动能生效、显示的不能

修复方式：注册完 LVGL 显示后，**直接对 LCD 调用 `esp_lcd_panel_mirror()`**，绕开被跳过的那条路径；显示与触摸的 Y 轴一起改，保证画面和玻璃一致。

相关代码见 `esp32_p4_wifi6_touch_lcd_7b.c` 中 `bsp_display_lcd_init()` 末尾。

### 6. 分区表（按 32 MB Flash 重做）

```
# Name,   Type, SubType, Offset,   Size
factory,  app,  factory, 0x10000,  0x400000   # 4 MB 应用
nvs,      data, nvs,     0x410000, 64K        # 放在 app 之后
deck,     data, 0x40,    0x420000, 0xBE0000   # 约 12 MB 图库
```

`nvs` 特意放在 app 之后：发布固件是从 0x0 整片写入的原始镜像，会把 app 以下的内容（含空隙）全部重写，若 nvs 仍在默认的 0x9000，每次刷机都会丢掉已保存的显示设置。

### 7. 关键 sdkconfig 配置

```ini
CONFIG_IDF_TARGET="esp32p4"
CONFIG_ESP32P4_REV_MIN_300=y      # 芯片是 rev v3.2，必须开
CONFIG_ESPTOOLPY_FLASHSIZE_32MB=y
CONFIG_ESPTOOLPY_FLASHMODE_QIO=y
CONFIG_ESP_CONSOLE_NONE=y         # UART0 要留给协议，不能有 console 抢占
CONFIG_TINYUSB_CDC_ENABLED=y      # USB 2.0 口做高速同步链路
CONFIG_SPIRAM=y
CONFIG_SPIRAM_MODE_HEX=y
CONFIG_SPIRAM_SPEED_200M=y
CONFIG_STREAM32_DECK_MAX_KEYS=40  # 1024x600，每页最多 40 键
```

### 8. 双传输链路

- **UART0**：TX/RX = GPIO37 / GPIO38 → CH343 桥 → `COM6`，固定 115200，跑 Stream32 JSON 协议
- **USB 2.0 HS**：作为 CDC-ACM 链路，设备名 `Stream32 Waveshare 7B`，串口序号取自 MAC，用于快速同步图库（比 UART 快约两个数量级）

两条链路共用同一 `deviceId`，桌面端会自动保留更快的那条。

---

## 三、必须知道的运行环境

### ESP-IDF 必须 ≥ 5.5（最重要）

**IDF 5.4.x 无法在这块板上启动**：刷进去后会在 `pmu_param: hp_cali_dbias` 处反复 `CHIP_LP_WDT_RESET`，没有任何应用日志。

已做对照验证：连官方最小 `hello_world` 用 5.4.5 编译烧录也是同样的复位循环；而原厂固件内记录的版本是 **v5.5.6**。换用 IDF 5.5.6 后一次点亮。微雪文档亦推荐 5.5.1 ~ 5.5.4。

本仓库的 `main/idf_component.yml` 已相应声明 `idf: ">=5.5,<5.6"`。

### Windows 中文路径会让编译失败

若工程路径含中文（例如 `D:\DeepSeek\ESP32开发`），gcc 响应文件里的 `-I` 会带上非 ASCII 字符，编译报：

```
fatal error: sdkconfig.h: No such file or directory
```

规避办法：把工程**物理复制到纯 ASCII 路径**再编译；另外 kconfgen 阶段需要设置 `PYTHONUTF8=1`。PowerShell 脚本内不要写中文字面量（Windows PowerShell 5.1 按 GBK 读取 .ps1 会乱码），改用 `$PSScriptRoot` 拼路径。

---

## 四、编译与烧录

以 IDF 5.5.6 为例：

```bash
# 1. 激活环境
idf.py --version        # 确认是 v5.5.x

# 2. 进入板级固件目录（建议放在纯 ASCII 路径下）
cd boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware

# 3. 编译
idf.py build

# 4. 烧录（合并镜像从 0x0 写入）
python -m esptool --chip esp32p4 --port COM6 --baud 921600 write_flash 0x0 <合并镜像.bin>
```

若需生成从 0x0 整片写入的合并镜像：

```bash
python -m esptool --chip esp32p4 merge_bin -o out.bin \
  0x2000 build/bootloader/bootloader.bin \
  0x8000 build/partition_table/partition-table.bin \
  0x10000 build/stream32_waveshare_esp32_p4_wifi6_touch_lcd_7b.bin
```

烧录端口是 **USB TO UART** 那个 Type-C（CH343）。若进不了下载模式：按住 **BOOT** 再上电/复位，然后烧录。

---

## 五、桌面端说明

上游桌面端（`desktop/`）从 GitHub Releases 拉取板卡目录，其中**没有这块自定义板**，因此设备列表里不会出现该板。

为此新增了 `boards/tools/make-local-catalog.js`，可从 `board.json` 与编译产物生成一份 released 格式的本地 `catalog-v1.json`（含正确的镜像大小与 SHA-256）。

桌面端仅在**源码运行模式**（未打包）下接受以下环境变量覆盖：

```powershell
$env:STREAM32_BOARD_CATALOG_URL = 'http://127.0.0.1:8000/catalog-v1.json'
$env:STREAM32_BOARD_ASSET_BASE_URL = 'http://127.0.0.1:8000/'
npm start
```

（把 `boards/dist/` 目录用任意静态服务暴露在该地址即可。）

---

## 六、验证结果

- IDF 5.5.6 编译通过，应用分区占用约 81%
- 启动日志：MIPI-DSI + EK79007 初始化成功，GT911 在 `0x5D` 找到
- hello 握手返回 `boardId = waveshare-esp32-p4-wifi6-touch-lcd-7b`、`firmwareVersion = 0.1.0`
- 布局下发返回 `layout-ack`（`keyPx = 180`）
- 触摸与按键事件正常回报：`{"type":"press","page":0,"index":5,"phase":"up"}`
- 屏幕方向修复后画面与触摸一致

---

## 七、上游功能与协议

桌面端能力（多页 deck、快捷键、文本输入、鼠标、音频控制、插件、社区 deck、Companion 接入）与串口 JSON 协议均为上游原有设计，本改造未改动协议语义，仅新增板级支持。

协议细节请查阅上游文档：<https://github.com/FadyFaheem/Stream32>

---

## 八、协议与授权

- 上游项目：MIT License，见 [LICENSE](LICENSE)
- 本仓库为内部改造版本，保留上游全部版权与许可声明
- 内嵌的微雪 BSP 源码版权归 Waveshare / Espressif 所有，许可见
  `boards/waveshare-esp32-p4-wifi6-touch-lcd-7b/firmware/components/waveshare_bsp/LICENSE`
