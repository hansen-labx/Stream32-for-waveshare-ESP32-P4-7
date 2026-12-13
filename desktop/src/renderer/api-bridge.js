// ============================================================================
// HTTP 桥接层：把 Electron preload 暴露的 window.stream32 接口
// 映射到本地 HTTP 服务。
//
// 设计意图：渲染层（desktop/src/renderer）本来就是纯网页代码，它只通过
// window.stream32 这一个对象访问原生能力。因此换掉 Electron 外壳时，
// 只要在网页里塞进一个同形状的实现，渲染层一行都不用改。
//
// 两类接口：
//   - 请求-响应：POST /api/<method>，body 是参数数组
//   - 事件推送：EventSource 订阅 /events，外壳随时往下推
//
// 事件这部分不能省。页面靠 onSerialPortList 拿到串口列表，靠 onFocusChange
// 跟踪前台应用，靠 onUpdateStatus 显示更新进度——只做请求-响应的话，
// 串口永远列不出来，表现就是「连不上设备」。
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
    installUpdate: 0,
    listAudioApps: 0,
    listAudioOutputDevices: 0,
    listBoards: 1,
    listCommunityDecks: 1,
    listDecks: 0,
    listPlugins: 1,
    listPullRequestBuilds: 0,
    listTemplates: 0,
    loadTemplate: 5,
    logDiagnosticLine: 2,
    openCommunityShareGuide: 0,
    openLogs: 0,
    registerDeck: 3,
    removeCompanionSurface: 1,
    removeDeck: 2,
    renameDeck: 3,
    restoreBackup: 0,
    runAction: 2,
    runProfileOperation: 3,
    runStatusCommand: 2,
    runStatusJsonCommand: 2,
    saveDeck: 2,
    saveDeckProfiles: 2,
    selectSerialPort: 2,
    // 常驻串口：串口由外壳长期持有，页面关掉也不影响板子按键。
    serialConnect: 1,
    serialDisconnect: 0,
    serialStatus: 0,
    serialWrite: 1,
    serialSetTarget: 3,
    applyTarget: 3,
    sendCompanionKeyPress: 3,
    setAutoStart: 1,
    setCompanionSettings: 1,
    setDeckBrightness: 2,
    setDeckCompanion: 2,
    setDisplaySettings: 1,
    setLanguage: 1,
    setUpdateSettings: 1,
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

  // ── 事件订阅 ──────────────────────────────────────────────────────────────
  //
  // 与 preload 的 onXxx(callback) 形状一致：调用即注册，返回取消函数。
  // 底层是一条共享的 EventSource，避免每个订阅各开一条连接。

  let source = null;
  const listeners = new Map();

  function ensureSource() {
    if (source !== null) {
      return;
    }

    source = new EventSource(`${BASE}/events`);

    // 断线后 EventSource 会自动重连，这里不需要额外处理；
    // 但要保证重连时不会重复注册监听。
    source.onopen = () => {
      // 连接建立后，让页面重新拉一次可能需要补的状态
      emit('bridge:reconnected', {});
    };

    // 收到任一命名事件时分发给对应订阅者
    for (const name of EVENT_NAMES) {
      source.addEventListener(name, (message) => {
        let data = null;

        try {
          data = JSON.parse(message.data);
        } catch {
          data = message.data;
        }

        emit(name, data);
      });
    }
  }

  function emit(name, payload) {
    const set = listeners.get(name);

    if (!set) {
      return;
    }

    for (const callback of set) {
      try {
        callback(payload);
      } catch (error) {
        console.error(`listener for ${name} failed`, error);
      }
    }
  }

  function on(name, callback) {
    ensureSource();

    if (!listeners.has(name)) {
      listeners.set(name, new Set());
    }

    listeners.get(name).add(callback);

    // 与 preload 一致：返回取消订阅的函数
    return () => {
      const set = listeners.get(name);

      if (set) {
        set.delete(callback);
      }
    };
  }

  // 外壳可能推送的事件名，与 preload.js 的 onXxx 一一对应。
  const EVENT_NAMES = [
    'serial:port-list',
    'serial:status',
    'serial:hello',
    'serial:press',
    'serial:message',
    'focus:changed',
    'focus:status',
    'updater:status',
    'power:lock-state',
    'boards:download-progress',
    'companion:key-state',
    'companion:keys-clear',
    'companion:status',
  ];

  api.onSerialPortList = (callback) => on('serial:port-list', callback);
  api.onSerialStatus = (callback) => on('serial:status', callback);
  api.onSerialHello = (callback) => on('serial:hello', callback);
  api.onSerialPress = (callback) => on('serial:press', callback);
  // 固件的全部上行消息（含 layout-ack / image-ack 等确认）
  api.onSerialMessage = (callback) => on('serial:message', callback);
  api.onFocusChange = (callback) => on('focus:changed', callback);
  api.onFocusStatus = (callback) => on('focus:status', callback);
  api.onUpdateStatus = (callback) => on('updater:status', callback);
  api.onMachineLockState = (callback) => on('power:lock-state', callback);
  api.onBoardDownloadProgress = (callback) =>
    on('boards:download-progress', callback);
  api.onCompanionKeyState = (callback) => on('companion:key-state', callback);
  api.onCompanionKeysClear = (callback) =>
    on('companion:keys-clear', callback);
  api.onCompanionStatus = (callback) => on('companion:status', callback);

  window.stream32 = api;
})();
