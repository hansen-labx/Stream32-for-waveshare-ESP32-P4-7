// 常驻串口会话：把「页面 → 板子」的写入从 Web Serial 转成常驻进程的串口。
//
// 背景：deck-runtime 的所有推送都在 this.sessions 里查会话，会话原来由
// 浏览器 Web Serial 建立。串口搬到常驻进程后 sessions 永远为空，于是
// 切换配置组 / 切换页面 / 下发按键都不会到达板子 —— 表现就是
// 「配置页面切换，屏幕没变化」。
//
// 这个适配器让常驻连接也表现为一个 session：提供 hello 和 send，
// send 把字节交给后端 serialWrite（常驻链路）转发。
(function () {
  'use strict';

  class ResidentSession {
    constructor({ api, hello }) {
      this.api = api;
      this.hello = hello;
      this.committedProfileId = null;
      this.profileInputBlocked = false;
      this.profileSyncInProgress = false;
      // 与 Web Serial 会话保持同形，避免 deck-runtime 里做类型判断
      this.link = 'resident';
      this.closed = false;
      this.writeQueue = Promise.resolve();
    }

    // 与 Web Serial 的 session.send 等价：收 Uint8Array，按行转发。
    //
    // 常驻链路的 serialWrite 一次写一条消息，所以这里按 \n 切开逐条发送。
    // 串行化可以避免图片分片互相穿插。
    async send(bytes) {
      if (this.closed) {
        throw new Error('常驻串口已断开');
      }

      const text = new TextDecoder().decode(bytes);

      this.writeQueue = this.writeQueue.then(async () => {
        for (const line of text.split('\n')) {
          const trimmed = line.trim();

          if (trimmed === '') {
            continue;
          }

          await this.api.serialWrite(trimmed);
        }
      });

      return this.writeQueue;
    }

    close() {
      this.closed = true;
    }
  }

  window.ResidentSession = ResidentSession;
})();
