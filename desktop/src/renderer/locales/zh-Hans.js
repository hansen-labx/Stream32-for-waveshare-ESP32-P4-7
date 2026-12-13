// 简体中文语言包
//
// key   = 英文原文（必须与界面上的文字逐字一致，空白会被折叠）
// value = 中文译文
//
// 上游 Stream32 升级后若出现新的英文文案，只要在这里补一行即可；
// 没有对应条目的文案会原样显示英文，不会报错。

window.__stream32Locales = window.__stream32Locales || {};

window.__stream32Locales['zh-Hans'] = {
  // ── 导航与视图标题 ──────────────────────────────
  Deck: '按键面板',
  Devices: '设备',
  Community: '社区',
  'Flash board': '刷写板卡',
  Settings: '设置',
  'Device manager': '设备管理',
  'Desktop settings': '桌面端设置',
  'Shared decks': '共享面板',
  'Action plugins': '动作插件',

  // ── 通用按钮 ────────────────────────────────────
  Cancel: '取消',
  Close: '关闭',
  Confirm: '确认',
  Save: '保存',
  Delete: '删除',
  Remove: '移除',
  Rename: '重命名',
  Duplicate: '复制一份',
  Copy: '复制',
  Cut: '剪切',
  Paste: '粘贴',
  Clear: '清除',
  Change: '更改',
  Refresh: '刷新',
  Export: '导出',
  Import: '导入',
  Search: '搜索',
  None: '无',
  add: '添加',
  'Add image': '添加图片',
  'Add profile': '添加配置组',
  'Add exit code': '添加退出码',
  'Clear key': '清除按键',
  'Save key': '保存按键',
  'Test action': '测试动作',
  'Check now': '立即检查',
  'Open logs': '打开日志',
  'Share your deck': '分享你的面板',

  // ── 面板（Deck）视图 ────────────────────────────
  'Device': '设备',
  'Nickname': '昵称',
  'Offline': '离线',
  'Profiles': '配置组',
  'Rows': '行数',
  'Columns': '列数',
  'Focus rules': '焦点规则',
  'Appearance': '外观',
  'Behavior': '行为',
  'Image': '图片',
  'Action': '动作',
  'Live state': '实时状态',
  'Local toggle': '本地开关',
  'Clock': '时钟',
  'Focused app': '当前应用',
  'Status command': '状态命令',
  'JSON status command': 'JSON 状态命令',
  'On image': '开启时图片',
  'Label': '标签',
  'Key color': '按键颜色',
  'Text color': '文字颜色',
  'Icon library': '图标库',
  'Icon size': '图标大小',
  'Label lines': '标签行数',
  'Clock format': '时钟格式',
  '12-hour': '12 小时制',
  '24-hour': '24 小时制',
  'On key color': '按键颜色（开启时）',
  'On label': '标签（开启时）',
  'On text color': '文字颜色（开启时）',
  'Make page default': '设为默认页面',
  'Make profile default': '设为默认配置组',
  'Profile name': '配置组名称',
  '+ Page': '+ 页面',
  '+ Profile': '+ 配置组',
  'Remove page': '移除页面',
  'Page focus rule': '页面的焦点规则',
  'Profile focus rule': '配置组的焦点规则',
  'Page app match on this computer': '本机上该页面对应的应用',
  'Profile app match on this computer': '本机上该配置组对应的应用',
  'Save page match': '保存页面匹配',
  'Save profile match': '保存配置组匹配',
  'Use focused app': '使用当前应用',
  'No Stream32 deck yet': '还没有按键面板',
  'No Stream32 device is connected.': '未连接任何 Stream32 设备。',
  'Flash a board and connect it over USB to start configuring keys, pages, and actions.':
    '先刷写一块板卡并通过 USB 连接，然后就能开始配置按键、页面和动作。',
  'Flash and connect the board, then touch its display.':
    '刷写并连接板卡后，触摸它的屏幕。',
  'Touch the display to test input.': '触摸屏幕以测试输入。',
  'Choose an action': '选择一个动作',
  'Search built-in controls and installed plugins.': '搜索内置动作与已安装插件。',
  'Search Stream32 and installed plugins': '搜索 Stream32 与已安装插件',
  'No actions match that search.': '没有匹配的动作。',
  'No icons match that search.': '没有匹配的图标。',
  'This action is ready to use.': '该动作可用。',
  'Nothing was recorded.': '没有录制到内容。',
  'No changes were made.': '没有任何改动。',

  // ── 设备视图 ────────────────────────────────────
  'ESP32 display board': 'ESP32 显示屏板卡',
  'Your Stream32 boards': '你的 Stream32 板卡',
  'Manual connection': '手动连接',
  'Connect COM port': '连接 COM 口',
  'Refresh ports': '刷新端口',
  'USB / COM port': 'USB / COM 端口',
  'Choose a USB / COM port': '选择一个 USB / COM 端口',
  'No USB or COM port selected.': '未选择 USB 或 COM 端口。',
  'Refresh to find USB / COM ports': '刷新以查找 USB / COM 端口',
  'No USB / COM ports found.': '未找到 USB / COM 端口。',
  'Scanning…': '正在扫描…',
  'Scanning for USB / COM ports…': '正在扫描 USB / COM 端口…',
  'Preparing verified firmware…': '正在准备已验证的固件…',
  'Firmware flashed and connected successfully.': '固件刷写并连接成功。',
  'Previously authorized USB port restored.': '已恢复之前授权的 USB 端口。',
  'If auto-connect misses your deck, choose its USB / COM port.':
    '如果自动连接没找到你的面板，请手动选择它的 USB / COM 端口。',
  'Scan for devices': '扫描设备',
  'No Stream32 boards yet. Flash a board or plug one in, then Scan for devices.':
    '还没有 Stream32 板卡。刷写或插上一块板卡，然后点击「扫描设备」。',
  'See connected boards, push firmware updates, rename them, and disconnect from one place.':
    '在一处查看已连接的板卡、推送固件更新、重命名以及断开连接。',
  'Test USB and touch': '测试 USB 与触摸',
  'Reconnect Stream32 screen': '重新连接 Stream32 屏幕',
  'Display brightness': '显示亮度',
  'Screen rotation': '屏幕旋转',
  'Invert display colours': '反色显示',
  'Colour order': '色彩顺序',
  'Turn this on if the screen looks like a photographic negative.':
    '如果屏幕看起来像照片底片，请开启此项。',
  'Turning the screen re-sizes the keys, so every icon is sent again.':
    '旋转屏幕会改变按键尺寸，因此所有图标都会重新发送。',
  'Artwork is re-sent at the new size. Keys and labels do not move.':
    '图片会按新尺寸重新发送，按键与标签位置不变。',
  'Longer labels wrap instead of being cut short. Icons shrink to fit.':
    '较长的标签会换行显示而不会被截断，图标相应缩小以适配。',
  'Try these with the rotation above if the screen reads backwards or upside down.':
    '如果画面左右相反或上下颠倒，配合上面的旋转设置调整。',
  'Pick whichever stops red and blue trading places. The board keeps the answer.':
    '选择能使红蓝不再互换的那一项。板卡会记住这个设置。',
  'Requires the Stream32 desktop app to be running on this computer.':
    '需要 Stream32 桌面端在本机运行。',
  'Companion surface': 'Companion 画布',
  'Built in': '内置',

  // ── 刷写视图 ────────────────────────────────────
  'Choose and flash your board': '选择并刷写你的板卡',
  'Flash Stream32 firmware': '刷写 Stream32 固件',
  'Flash a board': '刷写板卡',
  'Firmware': '固件',
  'I confirmed the board silkscreen matches': '我已确认板卡丝印与以下一致',
  'the selected board and revision': '所选板卡与版本',
  'Select the board, choose its USB port, and confirm the revision.':
    '选择板卡、选择它的 USB 端口，并确认版本。',
  'No supported board is available.': '没有可用的受支持板卡。',
  'Full erase (slow troubleshooting)': '完全擦除（缓慢，仅用于排障）',
  'Erases the entire flash chip, including all saved layouts and artwork. Leave this off for normal firmware updates.':
    '擦除整个 Flash 芯片，包含所有已保存的布局与图片。常规固件更新请保持关闭。',
  'Flash and startup recovery steps': '刷写与启动恢复步骤',
  'Loading board support…': '正在加载板卡支持…',
  'Refresh support': '刷新板卡支持',
  'Install onto': '安装到',

  // ── 设置视图 ────────────────────────────────────
  'Start on login': '开机启动',
  'Launch Stream32 quietly when you sign in.': '登录时静默启动 Stream32。',
  'Display idle timeout': '显示器空闲超时',
  'Turn deck displays off after no touch activity. Always on keeps them lit.':
    '无触摸操作一段时间后关闭面板显示。「常亮」则保持点亮。',
  'Always on': '常亮',
  'Default display brightness': '默认显示亮度',
  'Used by decks that advertise brightness control and have no value of their own. Override a single board in Devices.':
    '供支持亮度控制且自身未设值的面板使用。可在「设备」中单独覆盖某块板卡。',
  'Sleep displays when computer locks': '电脑锁屏时休眠显示',
  'Wake them after unlock; touch remains available for idle wake.':
    '解锁后唤醒；空闲唤醒仍可通过触摸实现。',
  'Backup and restore': '备份与恢复',
  'Save or replace settings, all decks, artwork, and user plugins.':
    '保存或恢复设置、所有面板、图片以及用户插件。',
  'Export backup': '导出备份',
  'Restore backup': '恢复备份',
  'Diagnostics': '诊断',
  'View persistent logs or export a redacted system summary.':
    '查看持久日志，或导出一份已脱敏的系统摘要。',
  'Export diagnostics': '导出诊断信息',
  'Update channel': '更新通道',
  'Stable': '稳定版',
  'Nightly': '每日构建',
  'Nightly builds carry unreleased changes from main and can be unstable.':
    '每日构建包含 main 分支上未发布的改动，可能不稳定。',
  'Developer mode': '开发者模式',
  'Adds builds of labelled pull requests to the channel list.':
    '把带标签的拉取请求构建加入通道列表。',
  'Bitfocus Companion': 'Bitfocus Companion',
  'Adds the Satellite surface controls to Devices, so a deck can be handed to Companion.':
    '在「设备」中加入 Satellite 画布控制，从而把面板交给 Companion。',
  'Host': '主机',
  'Port': '端口',
  'Hand a deck to Companion as a Satellite surface. Companion draws the buttons and receives the presses while Stream32 keeps the USB connection.':
    '把面板作为 Satellite 画布交给 Companion。由 Companion 绘制按键并接收按压，Stream32 保持 USB 连接。',
  'Clean all screens': '清空所有屏幕',

  // ── 动作插件 ────────────────────────────────────
  'Curated JSON plugins': '精选 JSON 插件',
  'Install reviewed declarative manifests. Plugins cannot run JavaScript, native code, commands, or shell operations.':
    '安装经过审核的声明式清单。插件不能运行 JavaScript、原生代码、命令或 shell 操作。',
  'Built into Stream32': 'Stream32 内置',
  'Manual manifests': '手动清单',
  'You can also copy a trusted JSON manifest into your user plugin directory, then reload.':
    '你也可以把可信的 JSON 清单复制到用户插件目录，然后重新加载。',
  'Reload manual plugins': '重新加载手动插件',
  'Reload plugins': '重新加载插件',
  'Loading curated plugins…': '正在加载精选插件…',
  'Provider': '提供方',

  // ── 时间单位 ────────────────────────────────────
  'min': '分钟',
  '1 minute': '1 分钟',
  '5 minutes': '5 分钟',
  '10 minutes': '10 分钟',
  '15 minutes': '15 分钟',
  '30 minutes': '30 分钟',
  '1 hour': '1 小时',
  'Check every': '检查间隔',

  // ── 状态命令说明（保留技术名词） ────────────────
  'Stream32 runs this command on a timer and after the key\'s own action, and shows the appearance matching its exit code. Write the full path to any tool that is not built in: this does not run in your terminal\'s shell, so it does not have your terminal\'s PATH. An exit code with no appearance below, a command that cannot run, and one that hangs past five seconds all leave the key looking the way you saved it.':
    'Stream32 会定时运行该命令，并在按键自身动作完成后立即再运行一次，然后按退出码显示对应外观。对于非内置工具请写完整路径：它不在你终端的 shell 中运行，因此没有终端的 PATH。未配置外观的退出码、无法运行的命令、以及超过五秒仍未结束的命令，都会让按键保持你保存的外观。',
  'Stream32 runs this command on a timer and after the key\'s own action, and reads one JSON object from its output: "key_color" and "text_color" are #rrggbb, "label" is text, "icon" is an icon library name, and "image" names one of the images below or carries a "data:image/..." URL of its own (at most 24 KB); every field is optional, and image beats icon. A non-zero exit code, output that is not exactly this shape, more than 32 KB, and a command that hangs past five seconds all leave the key looking the way you saved it. Output is never logged.':
    'Stream32 会定时运行该命令，并在按键自身动作完成后立即再运行一次，然后从输出中读取一个 JSON 对象："key_color" 与 "text_color" 为 #rrggbb 颜色，"label" 为文本，"icon" 为图标库名称，"image" 指下面某张图片的名称或自带 "data:image/..." URL（最大 24 KB）；所有字段均可选，image 优先于 icon。非零退出码、输出格式不符、超过 32 KB、以及超过五秒未结束，都会让按键保持你保存的外观。输出内容不会被记录。',
  'Local toggle status exists only in Stream32 while the desktop app is running; it does not report remote app truth.':
    '本地开关状态仅在桌面端运行时存在于 Stream32 内部，并不代表远端应用的真实状态。',

  // ── 补漏 ────────────────────────────────────────
  'Decks published by other Stream32 owners. Installing one adds it as a new profile on the selected device and never replaces a profile you already have.':
    '其他 Stream32 用户发布的面板。安装后会作为新配置组加到所选设备上，绝不会替换你已有的配置组。',
  'Step 1': '步骤 1',
  'Step 2': '步骤 2',
  'Normal flashing replaces firmware sectors and preserves the saved deck partition.':
    '常规刷写只替换固件扇区，并保留已保存的面板分区。',
  '. Normal flashing replaces firmware sectors and preserves the saved deck partition.':
    '. 常规刷写只替换固件扇区，并保留已保存的面板分区。',
  'Custom…': '自定义…',
  'Preparing Stream32…': '正在准备 Stream32…',
  'Board support is current.': '板卡支持已是最新。',
  'Board support loaded from the verified local cache.':
    '板卡支持已从本地校验过的缓存加载。',
  'Nightly builds carry unreleased changes from main and can be unstable.':
    '每日构建包含 main 分支上未发布的改动，可能不稳定。',
  'Connect a device before installing a shared deck.':
    '安装共享面板前请先连接设备。',
  'No shared decks are available yet.': '暂无共享面板。',
  'No shared deck matches that search.': '没有匹配的共享面板。',
  'This action is ready to use.': '该动作可用。',

  // ── 按键面板：确认对话框与页面/配置组操作 ────
  'Add a page': '添加页面',
  'Add with Back key': '添加并返回上一页',
  'Add without': '不添加返回键',
  'Delete profile': '删除配置组',
  'Replace key': '替换按键',
  'Unsaved key changes': '按键修改未保存',
  'Save changes': '保存修改',
  'Discard changes': '放弃修改',
  'Add a profile': '添加配置组',
  'Duplicate': '复制一份',
  'Rename': '重命名',
  'Delete': '删除',
  'Remove page': '移除页面',
  'Back': '返回',
  'Profile': '配置组',
  'Page': '页面',
  'Default': '默认',
  'Rename profile': '重命名配置组',
  'Add profile': '添加配置组',
  'Remove device': '移除设备',
  'Remove plugin': '移除插件',
  'Restore and restart': '恢复并重启',
  'Cancel': '取消',

  // ── 动作编辑器与动作类型 ────────────────────────
  'Media control': '媒体控制',
  'Audio control': '音量控制',
  'Audio': '音频',
  'Keyboard shortcut': '键盘快捷键',
  'Type Text': '输入文字',
  'Type': '输入',
  'Mouse': '鼠标',
  'Open website': '打开网页',
  'Launch app / command': '启动程序 / 命令',
  'Go to page': '跳转到页面',
  'Switch profile': '切换配置组',
  'Sleep': '休眠',
  'Clean screen': '清屏',
  'Clean': '清屏',
  'Multi Action': '组合动作',
  'Multi': '组合',
  'Add action': '添加动作',
  'Add action step': '添加动作步骤',
  'Add delay': '添加延时',
  'Add delay step': '添加延时步骤',
  'Missing plugin action': '缺少插件动作',
  'This action is preserved': '此动作会被保留',
  'This step is preserved': '此步骤会被保留',
  'Record keys': '录制按键',
  'Stop recording': '停止录制',
  'Recording': '录制中',
  'Press keys to record them': '按下按键即可录制',
  'Record a sequence of key presses as steps': '将一串按键录制为多个步骤',
  'Record the pauses between presses': '记录按键之间的停顿',
  'Macro recording capture area': '按键录制捕获区域',
  'Ordered Multi Action steps': '组合动作的有序步骤',
  'System': '系统',
  'Web': '网页',
  'Media': '媒体',
  'Keyboard': '键盘',
  'Launcher': '启动器',

  'Open': '打开',
};
