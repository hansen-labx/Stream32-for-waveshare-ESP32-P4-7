// 生成的中文字体声明（Stream32 微雪 7B 版）
//
// 字体由 tools/make-cjk-font.js 用 Noto Sans SC（思源黑体，SIL OFL-1.1）
// 生成，覆盖 Unicode CJK 基本区全量汉字（20992 字）+ 中文标点 + 全角字符。
// 不使用 SimSun / 微软雅黑等商业字体。
//
// 只保留 20px 一个字号：单字号约 18.5 MB，32 MB Flash 里容不下第二个。
// 需要换字号时改 make-cjk-font.js 的 sizes 数组并同步改本文件与 CMakeLists。
//
// 重新生成（命令行里不要出现换行续行符）：
//   node firmware/tools/make-cjk-font.js <字体路径> <输出目录>
//
// 注意：生成出来的 .c 文件没有 extern "C" 保护，而 LVGL 是 C++ 编译的，
// 所以这里统一用 LV_FONT_DECLARE 声明（该宏已带 C 链接保护）。
#pragma once

#include "lvgl.h"

#ifdef __cplusplus
extern "C" {
#endif

LV_FONT_DECLARE(font_sc_20);

#ifdef __cplusplus
}
#endif
