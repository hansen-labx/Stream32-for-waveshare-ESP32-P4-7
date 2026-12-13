# 已修好的问题与回归测试清单

这份清单记录**已经修好并被测试锁住**的行为。改动相关代码后，
运行 `go test ./...` 必须全绿；任何一条变红都说明把老问题改回去了。

---

## 1. 关掉配置页面，按键照样能用（架构基石）

**要求**：串口由后台常驻进程持有，页面只是配置界面。

**为什么重要**：曾经串口由浏览器 Web Serial 持有，页面一关连接就断，
板子所有按键失效。

| 保护点 | 位置 |
|---|---|
| 串口常驻、握手重试、断线重连 | `serial_link.go` |
| 板子报 page/index → 解析动作 → 执行 | `serial_actions.go` |
| 启动自动连接（按 board.json 的 VID/PID，不写死端口） | `serial_autoconnect.go` |

**回归测试**
- `TestResolveKeyAction` — 不依赖页面/串口，直接验证动作解析
- `TestPageActionImplemented` — page/sleep/clean 不能报"尚未实现"
- `TestPageActionUpdatesActivePage` — 翻页要更新主机侧当前页
- `TestProfileActionSwitchesTarget` — 切配置组要换解析目标

**反面案例（都真实发生过）**
- ❌ 页面关掉后按键失效 → 串口必须在常驻进程
- ❌ `动作类型 page 尚未实现` → page/profile/sleep/clean 必须在 Go 侧实现
- ❌ 连到 COM1 收不到事件 → 不能"随便找个端口凑数"，打不开就重试

---

## 2. 端口选择必须通用

**要求**：换机器（COM6→COM10）、换板子（CH343/CP210x/原生USB）都要能用。

**做法**
- 优先用 `board.json` 里的 `usbFilters` 认板子（不写死单一 VID）
- 认不出来就等用户自己在托盘「选择串口」里指认
- 选择写进 settings.json，下次启动优先用

**回归测试**
- `TestBoardUSBFilters` — 必须能看到多颗桥，说明没写死
- `TestRememberSerialPortOrder` — 新选的排最前、不重复

**反面案例**
- ❌ 写死 `COM6` → 换机器就废
- ❌ 写死只有 CH343 的 VID → 换板子/换线就废

---

## 3. 板子中文不乱码

**要求**：按键中文标签字形正确。

**根因**：字体 4bpp 全量 CJK 时位图 18MB，`bitmap_index` 超出 LVGL 位宽
回绕（编译期有 `-Woverflow 2664150 -> 566998`），运行期字形错乱。

**做法**
- 字体改 `bpp: 1`，只生成 20px 一档
- 位图索引最大 870585，安全落在 1048575 内
- 走 `deck_ui_set_label_font()` 由板级注册，标签高度用实际字体行高

**检查方法**：固件编译**零 overflow 警告**。出现该警告说明字体参数被改回去了。

---

## 4. 翻页不闪屏

**要求**：切页时不白屏、不黑屏、不叠影。

**两个根因（都已修）**
1. `build_page_locked()` 每次都 `lv_screen_load()` → 整块面板标脏全屏重绘
   → **改为只在首次建屏时 load**
2. `reload_artwork()` 先全部释放再从 flash 读回 → 图片闪一下
   → **改为按 CRC 复用**，只释放新页用不到的槽位

**保护点**
- `deck_cells_invalidate()` 必须在**每一处** `lv_obj_clean(s_deck_screen)` 后调用

**反面案例**
- ❌ 复用按键缓存却不清空 → 对已释放对象调用 `lv_obj_clean()`
  → `Guru Meditation (Load access fault)` 崩溃重启
  （定位方法：`riscv32-esp-elf-addr2line` 反查 MEPC）

---

## 5. 动作能选、能执行

**要求**：动作编辑器里所有动作可选，点了有反应。

**根因**
- `actionCapabilities()` 返回裸布尔值，但页面按 `capabilities[t].available`
  读取 → 全部显示"Not supported" → **必须返回 `{available, reason}`**
- 页面发的字段和 Go 读的不一致（快捷键 `key` 不是 `keys`；媒体键
  `command` 不是 `operation`；鼠标完全没实现）

**回归测试**：动作执行链由 `TestPageAction*` / `TestProfileAction*` 覆盖

---

## 6. 构建必须重建 bundle

**要求**：改了 `renderer.js` 就要真的进 exe。

**根因**：配置页加载的是 `renderer.bundle.js`，构建脚本曾只复制源码
不重新打包 → exe 里是旧页面 → 表现为"串口按钮点了没反应"。

**做法**：`tools/build.go` 的 `buildBundle()` 在每次构建前用 esbuild 重新打包。

**检查方法**：改完 `renderer.js` 后，`web/renderer.bundle.js` 的修改时间
应该跟着变。

---

## 环境相关的坑（不是代码问题）

| 现象 | 原因 | 处理 |
|---|---|---|
| `sdkconfig.h: No such file` | 中文路径被 gcc 解析乱码 | 在纯英文路径（`D:\s32fw`）编译 |
| `requires chip revision v0.1-v1.99` | 旧 sdkconfig 锁着 rev<3.0 | 删掉 sdkconfig 重新生成 |
| PowerShell 读写中文乱码 | GBK/UTF-8 混淆 | 用 Node 写文件，`.go`/`.ps1` 注释只用 ASCII |
