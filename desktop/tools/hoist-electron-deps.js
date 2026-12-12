#!/usr/bin/env node
// 把 pnpm 虚拟存储里的包提升（复制）到 node_modules 顶层。
//
// 用途：本项目用 pnpm 的 hoisted 模式安装，但某些传递依赖仍会留在
// node_modules/.pnpm/ 里，而 Electron 主进程在运行时按 Node 的传统
// 解析规则 require()，找不到它们就会崩（最典型的是
//   Error: Cannot find module 'fs-extra'
//   Require stack: node_modules/electron-updater/out/main.js
// ）。
//
// 这个脚本读取 electron-updater 声明的依赖，逐个从 .pnpm 里找到对应
// 版本复制到顶层，并递归补齐它们的依赖，直到不再缺包为止。
//
// 用法：node tools/hoist-electron-deps.js
const fs = require('node:fs');
const path = require('node:path');

const desktopDir = path.resolve(__dirname, '..');
const nodeModules = path.join(desktopDir, 'node_modules');
const pnpmStore = path.join(nodeModules, '.pnpm');

// 依赖图从这些入口出发（Electron 主进程会直接 require 它们）。
const ROOTS = ['electron-updater'];

function readJson(file) {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch {
    return null;
  }
}

function isRealPackageDir(dir) {
  return fs.existsSync(path.join(dir, 'package.json'));
}

function findInStore(name) {
  if (!fs.existsSync(pnpmStore)) {
    return [];
  }

  // .pnpm 的目录名形如 fs-extra@10.1.0 或 fs-extra@10.1.0_peer@1.0.0
  const prefix = `${name}@`;
  return fs
    .readdirSync(pnpmStore)
    .filter((entry) => entry.startsWith(prefix))
    .map((entry) => path.join(pnpmStore, entry, 'node_modules', name))
    .filter(isRealPackageDir);
}

function pickBest(candidates) {
  // 取版本号最大的那个，足以满足 ^x 这类范围。
  const scored = candidates.map((dir) => {
    const pkg = readJson(path.join(dir, 'package.json')) || {};
    const parts = String(pkg.version || '0.0.0')
      .split('-')[0]
      .split('.')
      .map((n) => Number.parseInt(n, 10) || 0);
    return { dir, key: parts };
  });

  scored.sort((a, b) => {
    for (let i = 0; i < 3; i += 1) {
      if ((a.key[i] || 0) !== (b.key[i] || 0)) {
        return (b.key[i] || 0) - (a.key[i] || 0);
      }
    }
    return 0;
  });

  return scored.length > 0 ? scored[0].dir : null;
}

function ensurePackage(name) {
  const target = path.join(nodeModules, name);

  if (isRealPackageDir(target)) {
    return readJson(path.join(target, 'package.json'));
  }

  const best = pickBest(findInStore(name));

  if (best === null) {
    console.warn(`  ! 存储里找不到 ${name}`);
    return null;
  }

  fs.cpSync(best, target, { recursive: true, dereference: true });
  console.log(`  + ${name}`);
  return readJson(path.join(target, 'package.json'));
}

function hoistDependenciesOf(name, seen) {
  const target = path.join(nodeModules, name);
  const pkg = readJson(path.join(target, 'package.json'));

  if (pkg === null || !pkg.dependencies) {
    return;
  }

  for (const dependency of Object.keys(pkg.dependencies)) {
    if (seen.has(dependency)) {
      continue;
    }

    seen.add(dependency);

    const copied = ensurePackage(dependency);

    if (copied !== null) {
      hoistDependenciesOf(dependency, seen);
    }
  }
}

if (!fs.existsSync(nodeModules)) {
  console.error('node_modules 不存在，请先安装依赖。');
  process.exit(1);
}

const seen = new Set();

for (const root of ROOTS) {
  if (!isRealPackageDir(path.join(nodeModules, root))) {
    console.warn(`跳过 ${root}：未安装`);
    continue;
  }

  console.log(`${root} 的依赖:`);
  hoistDependenciesOf(root, seen);
}

console.log('完成。');
