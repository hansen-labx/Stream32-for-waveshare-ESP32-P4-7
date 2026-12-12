// Stream32 运行时多语言层
//
// 设计目标：以最小代价实现多语言，且上游 Stream32 升级后无需改动本文件。
//
// 做法：不修改任何上游源码，只在 DOM 渲染之后把已知的英文原文替换成译文。
//   - 词典以「英文原文」为 key，所以上游新增文案只会以英文显示，不会报错
//   - MutationObserver 监听后续动态插入的节点，覆盖 JS 生成的文案
//   - 未知文案原样保留，因此升级上游时不会因为找不到翻译而崩
//
// 新增语言只需在同目录 locales/ 下加一个语言包并在此处注册。

(function () {
  'use strict';

  const STORAGE_KEY = 'stream32.lang';
  const FALLBACK = 'en';

  // 已注册的语言包：文件名 => 显示名
  const LANGUAGES = {
    en: { label: 'English', dictionary: null },
    'zh-Hans': { label: '简体中文', dictionary: null },
  };

  // 需要翻译的属性（提示类文本）
  const TRANSLATABLE_ATTRIBUTES = ['placeholder', 'title', 'aria-label'];

  let currentLanguage = FALLBACK;
  let dictionary = null;
  let observer = null;
  let translating = false;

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

    return Object.prototype.hasOwnProperty.call(dictionary, key)
      ? dictionary[key]
      : null;
  }

  function translateTextNode(node) {
    const original = node.nodeValue;

    if (!original) {
      return;
    }

    // 保留原有的首尾空白，只替换中间的文字
    const leading = /^\s*/.exec(original)[0];
    const trailing = /\s*$/.exec(original)[0];
    const translated = lookup(original);

    if (translated === null) {
      return;
    }

    const next = leading + translated + trailing;

    if (next !== original) {
      node.nodeValue = next;
    }
  }

  function translateAttributes(element) {
    for (const attribute of TRANSLATABLE_ATTRIBUTES) {
      const value = element.getAttribute(attribute);

      if (value === null) {
        continue;
      }

      const translated = lookup(value);

      if (translated !== null) {
        element.setAttribute(attribute, translated);
      }
    }
  }

  function translateSubtree(root) {
    if (root.nodeType === Node.TEXT_NODE) {
      translateTextNode(root);
      return;
    }

    if (root.nodeType !== Node.ELEMENT_NODE) {
      return;
    }

    // 不翻译脚本/样式/可编辑区域，也不碰用户输入的内容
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

    // 子元素上的属性也要处理
    for (const element of root.querySelectorAll('[placeholder],[title],[aria-label]')) {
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
            translateTextNode(mutation.target);
          } else if (mutation.type === 'childList') {
            for (const added of mutation.addedNodes) {
              translateSubtree(added);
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

  function applyLanguage(language) {
    const entry = LANGUAGES[language];

    if (entry === undefined) {
      return;
    }

    currentLanguage = language;
    dictionary = entry.dictionary;

    document.documentElement.lang = language === 'zh-Hans' ? 'zh-Hans' : 'en';

    if (dictionary === null) {
      // 没有词典（英文）时无法把已翻译的内容还原，
      // 所以切换语言后统一重载页面，保证状态干净。
      if (language !== FALLBACK) {
        return;
      }
    }

    translating = true;

    try {
      translateSubtree(document.body);
    } finally {
      translating = false;
    }

    updateSwitcher();
  }

  function detectLanguage() {
    const stored = localStorage.getItem(STORAGE_KEY);

    if (stored !== null && LANGUAGES[stored] !== undefined) {
      return stored;
    }

    // 跟随系统语言
    const preferred = (navigator.language || '').toLowerCase();

    if (preferred.startsWith('zh')) {
      return 'zh-Hans';
    }

    return FALLBACK;
  }

  function switchLanguage(language) {
    // 从译文切回英文需要还原原文，直接重载最稳
    localStorage.setItem(STORAGE_KEY, language);
    window.location.reload();
  }

  let switcher = null;

  function updateSwitcher() {
    if (switcher === null) {
      return;
    }

    const next = currentLanguage === 'zh-Hans' ? 'en' : 'zh-Hans';
    switcher.textContent = next === 'en' ? 'EN' : '中文';
    switcher.title =
      next === 'en' ? 'Switch to English' : '切换到简体中文';
  }

  function installSwitcher() {
    const nav = document.querySelector('.side-nav');

    if (nav === null) {
      return;
    }

    switcher = document.createElement('button');
    switcher.type = 'button';
    switcher.className = 'nav-item i18n-switcher';
    switcher.addEventListener('click', () => {
      switchLanguage(currentLanguage === 'zh-Hans' ? 'en' : 'zh-Hans');
    });

    nav.append(switcher);
    updateSwitcher();
  }

  function loadDictionary(language) {
    // 语言包以全局对象形式提供，避免依赖打包器
    const registry = window.__stream32Locales || {};
    const entry = registry[language];

    if (entry !== undefined) {
      LANGUAGES[language].dictionary = entry;
    }
  }

  window.__stream32I18n = {
    applyLanguage,
    switchLanguage,
    get language() {
      return currentLanguage;
    },
  };

  // 语言包脚本先于本文件加载；此处把词典挂进注册表
  for (const language of Object.keys(LANGUAGES)) {
    loadDictionary(language);
  }

  const initial = detectLanguage();

  applyLanguage(initial);
  installSwitcher();
  startObserver();
})();
