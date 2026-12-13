// 生成 Stream32 用的简体中文字体（LVGL 格式）
//
// 为什么用脚本而不是命令行：Windows 下 PowerShell/CMD 传参会把汉字
// 变成乱码（GBK 与 UTF-8 混淆），直接调用 lv_font_conv 的 API 可以
// 把字符集以 JS 字面量传入，不经过命令行编码。
//
// 字体选型：Noto Sans SC（思源黑体），SIL OFL-1.1 协议，可自由嵌入与
// 分发，是微软雅黑的开源等价物。不使用 SimSun / 微软雅黑等商业字体。
//
// 字符集：默认生成 Unicode CJK 基本区全量（0x4E00-0x9FFF，20992 字）
// 加中文标点与全角字符，覆盖所有常用汉字。压缩后约 18 MB，因此本板的
// app 分区已扩到 21 MB。
//
// 用法：
//   node tools/make-cjk-font.js [字体源路径] [输出目录] [--subset]
//     --subset  只生成界面与常用按键字（约 500 字，约 1.8 MB）
const fs = require('node:fs');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const args = process.argv.slice(2);
const subsetMode = args.includes('--subset');
const positional = args.filter((a) => !a.startsWith('--'));
const fontPath = positional[0] || 'C:/Windows/Fonts/NotoSansSC-VF.ttf';
const outDir = positional[1] || path.join(root, 'components/waveshare_bsp/fonts');

// 界面与常用按键字（--subset 模式用；缺字时可在此追加）
const SUBSET_SYMBOLS =
  '中文测试按键面板设备设置刷写板卡社区添加删除复制剪切粘贴清除更改刷新导出导入搜索无确认取消关闭保存移除重命名图片标签颜色文字图标行数行列配置组实时状态本地开关时钟当前应用命令列编辑页面焦点规则昵称离线固件版本选择安装连接端口扫描正在加载完成失败错误成功亮度旋转反色色彩顺序显示休眠常亮备份恢复诊断更新通道稳定每日构建开发者模式主机手动设备默认超时分钟小时间隔检查立即打开日志分享共享动作用管理器桌面端语言切换简体第一二三步骤常规替换扇区保留分区擦除整个芯片包含所有已保存布局请保持启动登陆静默登录唤醒空闲触摸仍可解锁后输入就绪不可用匹配适配缩小放大换行截断较长显示相应项记住红蓝互换停止辨别方向颠倒左右上下';

// lv_font_conv 的 range 是扁平三元组 [start, end, mapped_start]
const R = (start, end) => ({ range: [start, end, start] });

const FULL_RANGES = [
  R(0x20, 0x7e), // ASCII 可见字符
  R(0xa0, 0xff), // Latin-1 补充
  R(0x4e00, 0x9fff), // CJK 统一表意文字基本区（全量常用汉字）
  R(0x3000, 0x303f), // 中文标点
  R(0xff00, 0xffef), // 全角字符
];

const SUBSET_RANGES = [
  R(0x20, 0x7e),
  R(0xa0, 0xff),
  { symbols: SUBSET_SYMBOLS },
];

const RANGES = subsetMode ? SUBSET_RANGES : FULL_RANGES;

async function main() {
  if (!fs.existsSync(fontPath)) {
    console.error(`字体文件不存在: ${fontPath}`);
    process.exit(1);
  }

  fs.mkdirSync(outDir, { recursive: true });

  const convert = require('lv_font_conv/lib/convert');

  // 只生成 20px 一档：本板按键标签用它，其他字号没有使用者。
  //
  // bpp 必须是 1。全量 CJK（20992 字）在 bpp=4 时位图总量约 18MB，
  // 生成的 glyph bitmap_index 会超出 LVGL 的索引位宽而回绕——编译期
  // 就有 "-Woverflow 2664150 -> 566998" 警告，运行期表现为「字有出来
  // 但形状是错的/重影」。1bpp 把位图压到 1/4，索引落回安全范围，
  // 20px 的汉字在 1bpp 下依然清晰可读。
  const sizes = [{ size: 20, name: 'font_sc_20' }];

  console.log(
    subsetMode
      ? '生成子集字体（约 500 字）'
      : '生成全量字体（CJK 基本区 20992 字 + 标点 + 全角），1bpp',
  );

  for (const { size, name } of sizes) {
    const started = Date.now();
    const files = await convert({
      format: 'lvgl',
      bpp: 1,
      size,
      lv_font_name: name,
      lv_include: 'lvgl.h',
      output: `${name}.c`,
      font: [
        {
          source_path: fontPath,
          source_bin: fs.readFileSync(fontPath),
          ranges: RANGES,
        },
      ],
    });

    for (const [fileName, content] of Object.entries(files)) {
      const target = path.join(outDir, fileName);
      fs.writeFileSync(target, content);
      const mb = (fs.statSync(target).size / 1048576).toFixed(2);
      const secs = ((Date.now() - started) / 1000).toFixed(1);
      console.log(`  ${fileName}  ${mb} MB  (${secs}s)`);
    }
  }

  console.log('\n完成。');
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
