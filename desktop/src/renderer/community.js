// 模板页控制器：把原版 Stream32 的插件与动作做成可加载的按键配置。
//
// 取代了原来的「社区共享配置组」：拉取远程 deck 目录、安装别人的配置组。
// 现在数据全部来自本地后端 listTemplates / loadTemplate，加载时校验格数。

  class TemplateController {
    constructor({ api, document, onLoaded }) {
      this.api = api;
      this.document = document;
      this.onLoaded = onLoaded || (() => {});
      this.templates = [];
      this.devices = {};
      this.query = '';

      this.list = document.querySelector('#community-list');
      this.status = document.querySelector('#community-status');
      this.search = document.querySelector('#community-search');
      this.deviceSelect = document.querySelector('#community-device');
      this.refreshButton = document.querySelector('#community-refresh');

      if (this.search) {
        this.search.addEventListener('input', () => {
          this.query = this.search.value.trim().toLowerCase();
          this.renderList();
        });
      }

      if (this.deviceSelect) {
        this.deviceSelect.addEventListener('change', () => this.renderList());
      }

      if (this.refreshButton) {
        this.refreshButton.addEventListener('click', () => this.load());
      }
    }

    setStatus(message, state = 'idle') {
      if (!this.status) return;
      this.status.textContent = message;
      this.status.dataset.state = state;
    }

    // devices: {id: {name, profiles: {id: {name}}}}
    setDevices(devices) {
      this.devices = devices || {};

      if (!this.deviceSelect) return;

      const previous = this.deviceSelect.value;
      this.deviceSelect.replaceChildren();

      for (const [id, device] of Object.entries(this.devices)) {
        const option = this.document.createElement('option');
        option.value = id;
        option.textContent = device.name || id;
        this.deviceSelect.append(option);
      }

      if (previous && this.devices[previous]) {
        this.deviceSelect.value = previous;
      }
    }

    async show() {
      if (!this.templates.length) {
        await this.load();
      } else {
        this.renderList();
      }
    }

    async load() {
      this.setStatus('正在加载模板…', 'working');

      try {
        this.templates = await this.api.listTemplates();
      } catch (error) {
        this.setStatus(error.message, 'error');
        return;
      }

      this.setStatus(`${this.templates.length} 个按键配置模板`, 'ready');
      this.renderList();
    }

    currentProfile() {
      const device = this.devices[this.deviceSelect?.value];
      if (!device) return null;

      const profiles = device.profiles || {};
      const id = Object.keys(profiles)[0];
      if (!id) return null;

      return { deviceId: this.deviceSelect.value, profileId: id, profile: profiles[id] };
    }

    async apply(template, button) {
      const target = this.currentProfile();

      if (!target) {
        this.setStatus('请先选择设备（该设备需要有配置组）', 'error');
        return;
      }

      const page = (target.profile.pages || [])[0];

      if (!page) {
        this.setStatus('该配置组没有任何页面', 'error');
        return;
      }

      const originalText = button.textContent;
      button.disabled = true;
      button.textContent = '加载中…';

      try {
        await this.api.loadTemplate(
          target.deviceId,
          target.profileId,
          template.id,
          page.rows,
          page.cols,
        );
        this.setStatus(`已加载「${template.name}」到当前页面`, 'ready');
        await this.onLoaded(target.deviceId);
      } catch (error) {
        // 格数不匹配的提示原样显示，用户需要知道差多少格
        this.setStatus(error.message, 'error');
      } finally {
        button.disabled = false;
        button.textContent = originalText;
      }
    }

    renderList() {
      if (!this.list) return;

      this.list.replaceChildren();

      const matches = this.templates.filter((template) => {
        if (!this.query) return true;

        const haystack = [
          template.name,
          template.description,
          template.category,
          template.source,
        ]
          .filter(Boolean)
          .join(' ')
          .toLowerCase();

        return haystack.includes(this.query);
      });

      if (!matches.length) {
        const empty = this.document.createElement('p');
        empty.className = 'helper';
        empty.textContent = this.templates.length
          ? '没有匹配的模板。'
          : '暂无可用模板。';
        this.list.append(empty);
        return;
      }

      for (const template of matches) {
        const card = this.document.createElement('article');
        card.className = 'community-card template-card';

        const head = this.document.createElement('div');
        head.className = 'community-card-head';

        const title = this.document.createElement('h3');
        title.textContent = template.name;

        const badge = this.document.createElement('span');
        badge.className = 'plugin-state';
        badge.textContent = template.category || '内置';

        head.append(title, badge);

        const description = this.document.createElement('p');
        description.className = 'helper';
        description.textContent = template.description || '';

        const meta = this.document.createElement('p');
        meta.className = 'helper template-meta';
        const keyCount = Array.isArray(template.keys) ? template.keys.length : 0;
        meta.textContent = `需要 ${template.rows} 行 × ${template.cols} 列 · ${keyCount} 个按键 · ${template.source || '内置'}`;

        const actions = this.document.createElement('div');
        actions.className = 'community-card-actions';

        const load = this.document.createElement('button');
        load.className = 'button button-secondary';
        load.type = 'button';
        load.textContent = '加载';
        load.addEventListener('click', () => this.apply(template, load));
        actions.append(load);

        card.append(head, description, meta, actions);
        this.list.append(card);
      }
    }
  }

module.exports = { TemplateController };
