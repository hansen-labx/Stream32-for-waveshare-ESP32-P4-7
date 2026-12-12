// Stream32 运行时多语言层
//
// 设计目标：以最小代价实现多语言，且上游 Stream32 升级后无需改动本文件。
//
// 做法：不修改任何上游源码，只在 DOM 渲染之后把已知的英文原文替换成译文。
//   - 词典以「英文原文」为 key，所以上游新增文案只会以英文显示，不会报错
//   - MutationObserver 监听后续动态插入的节点，覆盖 JS 生成的文案
//   - 未知文案原样保留，因此升级上游时不会因为找不到翻译而崩
//
// 语言选择存在 settings.json（走主进程 IPC），而不是 localStorage：
// 应用从 file:// 加载，localStorage 在部分情况下不持久。

(function () {
  'use strict';

  const FALLBACK = 'en';

  // 已注册的语言包：key 与 settings.json 里保存的值一致
  const LANGUAGES = {
    en: { label: 'English', dictionary: null },
    'zh-Hans': { label: '简体中文', dictionary: null },
  };

  // 需要翻译的属性（提示类文本）
  const TRANSLATABLE_ATTRIBUTES = ['placeholder', 'title', 'aria-label'];

  // 部分文案由上游 JS 拼接生成（带插值），词典按整句查不到。
  // 这里用「正则 + 构造函数」处理，仍然不改上游源码。
  const DYNAMIC_PATTERNS = [
    {
      match: /^Running (.+?)\. Nightly builds carry unreleased changes from main and can be unstable\.$/,
      build: (m) => `当前版本 ${m[1]}。每日构建包含 main 分支上未发布的改动，可能不稳定。`,
    },
    {
      match: /^Running (.+?)\.$/,
      build: (m) => `当前版本 ${m[1]}。`,
    },
    {
      match: /^Updating board support…$/,
      build: () => '正在更新板卡支持…',
    },
    {
      match: /^(\d+) boards? available\.$/,
      build: (m) => `可用板卡 ${m[1]} 个。`,
    },
  ];

  function lookupDynamic(text) {
    const key = normalize(text);

    for (const pattern of DYNAMIC_PATTERNS) {
      const match = pattern.match.exec(key);

      if (match !== null) {
        return pattern.build(match);
      }
    }

    return null;
  }

  let currentLanguage = FALLBACK;
  let dictionary = null;
  let observer = null;
  let translating = false;
  // 原文缓存：切回英文时用它还原，避免重新加载页面
  const originalText = new WeakMap();
  const originalAttributes = new WeakMap();

  function normalize(text) {
    // 折叠空白：HTML 里的换行缩进不该影响匹配
    return String(text).replace(/\s+/g, ' ').trim();
  }

  function lookup(text) {
    if (dictionary === null) {
      return null;
    }

    const key = normalize(text);

    if (key === '') {
      return null;
    }

    if (Object.prototype.hasOwnProperty.call(dictionary, key)) {
      return dictionary[key];
    }

    return lookupDynamic(key);
  }

  function translateTextNode(node) {
    const current = node.nodeValue;

    if (!current) {
      return;
    }

    if (!originalText.has(node)) {
      // 首次遇到：记下英文原文
      originalText.set(node, current);
    }

    const source = originalText.get(node);
    const leading = /^\s*/.exec(source)[0];
    const trailing = /\s*$/.exec(source)[0];
    const translated = lookup(source);
    const next =
      translated === null ? source : leading + translated + trailing;

    if (next !== current) {
      node.nodeValue = next;
    }
  }

  function translateAttributes(element) {
    for (const attribute of TRANSLATABLE_ATTRIBUTES) {
      const current = element.getAttribute(attribute);

      if (current === null) {
        continue;
      }

      let cache = originalAttributes.get(element);

      if (cache === undefined) {
        cache = {};
        originalAttributes.set(element, cache);
      }

      if (cache[attribute] === undefined) {
        cache[attribute] = current;
      }

      const source = cache[attribute];
      const translated = lookup(source);

      if (translated !== null && translated !== current) {
        element.setAttribute(attribute, translated);
      } else if (translated === null && current !== source) {
        element.setAttribute(attribute, source);
      }
    }
  }

  function walk(root) {
    if (root.nodeType === Node.TEXT_NODE) {
      translateTextNode(root);
      return;
    }

    if (root.nodeType !== Node.ELEMENT_NODE) {
      return;
    }

    const tag = root.tagName;

    if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TEXTAREA') {
      return;
    }

    if (root.isContentEditable) {
      return;
    }

    translateAttributes(root);

    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        const parent = node.parentElement;

        if (parent === null) {
          return NodeFilter.FILTER_REJECT;
        }

        const parentTag = parent.tagName;

        if (
          parentTag === 'SCRIPT' ||
          parentTag === 'STYLE' ||
          parentTag === 'TEXTAREA' ||
          parent.isContentEditable
        ) {
          return NodeFilter.FILTER_REJECT;
        }

        return NodeFilter.FILTER_ACCEPT;
      },
    });

    let node = walker.nextNode();

    while (node !== null) {
      translateTextNode(node);
      node = walker.nextNode();
    }

    for (const element of root.querySelectorAll(
      '[placeholder],[title],[aria-label]',
    )) {
      translateAttributes(element);
    }
  }

  function startObserver() {
    if (observer !== null) {
      return;
    }

    observer = new MutationObserver((mutations) => {
      // 翻译过程中自身引发的变更不再回灌，避免死循环
      if (translating) {
        return;
      }

      translating = true;

      try {
        for (const mutation of mutations) {
          if (mutation.type === 'characterData') {
            // 上游 JS 改写过的文本：丢掉旧原文缓存，重新采样
            originalText.delete(mutation.target);
            translateTextNode(mutation.target);
          } else if (mutation.type === 'childList') {
            for (const added of mutation.addedNodes) {
              walk(added);
            }
          }
        }
      } finally {
        translating = false;
      }
    });

    observer.observe(document.body, {
      childList: true,
      subtree: true,
      characterData: true,
    });
  }

  function setTranslated(language) {
    currentLanguage = language;
    dictionary = LANGUAGES[language] ? LANGUAGES[language].dictionary : null;
    document.documentElement.lang = language;

    translating = true;

    try {
      walk(document.body);
    } finally {
      translating = false;
    }

    updateSwitcher();
  }

  function loadDictionary(language) {
    // 语言包以全局对象形式提供，避免依赖打包器
    const registry = window.__stream32Locales || {};
    const entry = registry[language];

    if (entry !== undefined && LANGUAGES[language] !== undefined) {
      LANGUAGES[language].dictionary = entry;
    }
  }

  let switcher = null;
  let captionElement = null;

  function updateSwitcher() {
    if (switcher === null) {
      return;
    }

    switcher.value = currentLanguage;

    if (captionElement !== null) {
      // 这个标签由本脚本创建，不在词典里，按当前语言直接给词
      captionElement.textContent =
        currentLanguage === 'zh-Hans' ? '语言' : 'Language';
    }
  }

  function buildSwitcher() {
    const nav = document.querySelector('.side-nav');

    if (nav === null) {
      return;
    }

    // 紧跟在导航按钮下方，与主视图区分离；不放进 .sidebar 的顶层，
    // 因为 .sidebar 是 space-between 三段布局，插进去会挤乱状态条位置。
    const field = document.createElement('label');
    field.className = 'i18n-field';

    const caption = document.createElement('span');
    caption.className = 'i18n-caption';
    captionElement = caption;

    switcher = document.createElement('select');
    switcher.className = 'i18n-select';
    switcher.setAttribute('aria-label', '语言');

    for (const [code, entry] of Object.entries(LANGUAGES)) {
      const option = document.createElement('option');
      option.value = code;
      option.textContent = entry.label;
      switcher.append(option);
    }

    switcher.addEventListener('change', async () => {
      const chosen = switcher.value;

      // 立即应用，再落盘；落盘失败也不回滚界面，只记日志
      setTranslated(chosen);

      try {
        await window.stream32?.setLanguage?.(chosen);
      } catch (error) {
        console.error('Could not persist language', error);
      }
    });

    field.append(caption, switcher);
    nav.after(field);
    updateSwitcher();
  }

  async function init() {
    // 先把语言包挂进注册表
    for (const language of Object.keys(LANGUAGES)) {
      loadDictionary(language);
    }

    let language = null;

    try {
      language = await window.stream32?.getLanguage?.();
    } catch (error) {
      console.error('Could not read language', error);
    }

    if (typeof language !== 'string' || LANGUAGES[language] === undefined) {
      // 没有保存过：跟随系统语言
      const preferred = (navigator.language || '').toLowerCase();
      language = preferred.startsWith('zh') ? 'zh-Hans' : FALLBACK;
    }

    setTranslated(language);
    buildSwitcher();
    startObserver();
  }

  window.__stream32I18n = {
    get language() {
      return currentLanguage;
    },
    set: setTranslated,
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
