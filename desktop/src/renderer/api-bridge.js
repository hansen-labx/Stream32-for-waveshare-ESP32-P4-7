// ============================================================================
// HTTP 桥接层：把 Electron preload 暴露的 window.stream32 接口
// 映射到本地 HTTP 服务。
//
// 设计意图：渲染层（desktop/src/renderer）本来就是纯网页代码，它只通过
// window.stream32 这一个对象访问原生能力。因此换掉 Electron 外壳时，
// 只要在网页里塞进一个同形状的实现，渲染层一行都不用改。
//
// 这份文件有两个用途：
//   1. 在浏览器里由 index.html 引入，接管 window.stream32
//   2. 在 Electron 里不加载（那边 preload 已经提供了真实现）
//
// 调用约定：POST /api/<method>，body 是 JSON 数组（即原调用的参数表），
// 返回 { ok: true, value } 或 { ok: false, error }。
// ============================================================================
(function () {
  'use strict';

  // 已由 preload 提供（Electron 模式）时不覆盖。
  // preload 会挂上 __native 标记；没有标记说明这是浏览器/HTTP 模式。
  if (window.stream32 && window.stream32.__native) {
    return;
  }

  const BASE = window.__STREAM32_API_BASE__ || '';

  async function call(method, args) {
    const response = await fetch(`${BASE}/api/${method}`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(args ?? []),
    });

    if (!response.ok) {
      throw new Error(`HTTP ${response.status} on ${method}`);
    }

    const payload = await response.json();

    if (!payload.ok) {
      throw new Error(payload.error || `${method} failed`);
    }

    return payload.value;
  }

  // 方法名与参数个数必须与 preload.js 保持一致，否则渲染层调用会错位。
  const METHODS = {
    // 设备与板卡
    addCompanionSurface: 1,
    checkForUpdates: 0,
    exportBackup: 0,
    exportDeck: 1,
    exportDiagnostics: 0,
    getActionCapabilities: 0,
    getAutoStart: 0,
    getBoardFirmware: 1,
    getCompanionSettings: 0,
    getDisplaySettings: 0,
    getFocusSnapshot: 0,
    getFocusStatus: 0,
    getLanguage: 0,
    getUpdateSettings: 0,
    importDeck: 1,
    installCommunityDeck: 2,
    installPlugin: 1,
    installUpdate: 0,
    listAudioApps: 0,
    listAudioOutputDevices: 0,
    listBoards: 1,
    listCommunityDecks: 1,
    listDecks: 0,
    listPluginCatalog: 1,
    listPlugins: 1,
    listPullRequestBuilds: 0,
    logDiagnosticLine: 2,
    openCommunityShareGuide: 0,
    openLogs: 0,
    registerDeck: 3,
    removeCompanionSurface: 1,
    removeDeck: 2,
    removePlugin: 1,
    renameDeck: 3,
    restoreBackup: 0,
    runAction: 2,
    runProfileOperation: 3,
    runStatusCommand: 2,
    runStatusJsonCommand: 2,
    saveDeck: 2,
    saveDeckProfiles: 2,
    selectSerialPort: 0,
    sendCompanionKeyPress: 3,
    setAutoStart: 1,
    setCompanionSettings: 1,
    setDeckBrightness: 2,
    setDeckCompanion: 2,
    setDisplaySettings: 1,
    setLanguage: 1,
    setUpdateSettings: 1,
    updatePlugin: 1,
  };

  const api = {};

  for (const [method, arity] of Object.entries(METHODS)) {
    if (arity === 0) {
      api[method] = () => call(method, []);
    } else {
      // 保留默认参数语义：调用方少传的尾部参数由服务端补默认值。
      api[method] = (...args) => call(method, args);
    }
  }

  window.stream32 = api;
})();
