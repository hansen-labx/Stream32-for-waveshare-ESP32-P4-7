// 本仓库的身份信息（改造版）
//
// 上游 Stream32 的所有写死地址都收敛到这里：升级通道、板卡目录、社区
// deck、插件目录、分享指南。上游发布新版本时，只要这些路径不变，把上游
// 代码合并进来后仍只需改这两个常量。
//
// 换到自己的 fork 时只改 OWNER / REPO 两行。
'use strict';

const OWNER = 'hansen-labx';
const REPO = 'Stream32-for-waveshare-ESP32-P4-7';

/** 仓库主页，用于「关于」「版本信息」等处 */
const REPOSITORY_URL = `https://github.com/${OWNER}/${REPO}`;

/** 发布产物基地址（electron-updater 的 GitHub provider 也读这里） */
const RELEASES_BASE_URL = `${REPOSITORY_URL}/releases/download`;

/** 列出 releases 的 REST 接口，用于预览构建通道 */
const RELEASES_API_URL =
  `https://api.github.com/repos/${OWNER}/${REPO}/releases?per_page=30`;

/** 社区 deck 的分享指南 */
const DECK_SHARE_GUIDE_URL = `${REPOSITORY_URL}/blob/main/decks/README.md`;

module.exports = {
  DECK_SHARE_GUIDE_URL,
  OWNER,
  REPO,
  RELEASES_API_URL,
  RELEASES_BASE_URL,
  REPOSITORY_URL,
};
