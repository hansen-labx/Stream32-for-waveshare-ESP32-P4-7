const { DeckController } = require('./deck');
const { DeviceController } = require('./device');
const { DeviceManager } = require('./device-manager');
const { CommunityController } = require('./community');
const navItems = document.querySelectorAll('.nav-item');
const views = new Map(
  ['deck', 'devices', 'community', 'flash', 'settings'].map((name) => [
    name,
    document.querySelector(`#view-${name}`),
  ]),
);

function showView(name) {
  for (const [viewName, view] of views) {
    view.hidden = viewName !== name;
  }

  for (const item of navItems) {
    item.dataset.active = String(item.dataset.view === name);
  }

  if (name === 'devices') {
    deviceManager.render();
  }

  if (name === 'community') {
    communityController.setDevices(deckController.devices);
    communityController.show();
  }

  if (name === 'settings') {
    loadTemplateList();
  }
}

for (const item of navItems) {
  item.addEventListener('click', () => showView(item.dataset.view));
}

document
  .querySelector('#deck-goto-flash')
  .addEventListener('click', () => showView('flash'));

const autoStartControl = document.querySelector('#autostart');
const backupExportButton = document.querySelector('#backup-export');
const backupRestoreButton = document.querySelector('#backup-restore');
const checkUpdatesButton = document.querySelector('#check-updates');
const dataToolsStatus = document.querySelector('#data-tools-status');
const developerModeControl = document.querySelector('#developer-mode');
const diagnosticsExportButton = document.querySelector('#diagnostics-export');
const displayBrightnessControl = document.querySelector('#display-brightness');
const displayIdleControl = document.querySelector('#display-idle-timeout');
const displayIdleCustomControl = document.querySelector('#display-idle-custom');
const displayIdleCustomField =
  document.querySelector('#display-idle-custom-field');
const logsOpenButton = document.querySelector('#logs-open');const sleepWhenLockedControl = document.querySelector('#sleep-when-locked');
const updateChannelHelp = document.querySelector('#update-channel-help');
const updateChannelSelect = document.querySelector('#update-channel');
const updateRow = document.querySelector('.update-row');
const updateStatus = document.querySelector('#update-status');

const UPDATE_BUSY_STATES = new Set(['available', 'checking', 'downloading']);
let updateReady = false;
let updateSettings = { developerMode: false, updateChannel: 'stable' };

// Key configuration templates replace the old plugin store.
async function loadTemplateList() {
  const status = document.querySelector('#template-status');
  const list = document.querySelector('#template-list');
  const deviceSelect = document.querySelector('#template-device');
  const profileSelect = document.querySelector('#template-profile');
  if (!list || !status || !deviceSelect || !profileSelect) return;

  const devices = deckController?.devices || {};
  const refreshProfiles = () => {
    profileSelect.replaceChildren();
    const device = devices[deviceSelect.value];
    for (const [id, profile] of Object.entries(device?.profiles || {})) {
      const option = document.createElement('option');
      option.value = id;
      option.textContent = profile.name || id;
      profileSelect.append(option);
    }
  };
  deviceSelect.replaceChildren();
  for (const [id, device] of Object.entries(devices)) {
    const option = document.createElement('option');
    option.value = id;
    option.textContent = device.name || id;
    deviceSelect.append(option);
  }
  refreshProfiles();
  deviceSelect.onchange = refreshProfiles;

  status.dataset.state = 'working';
  status.textContent = '加载模板…';
  let templates = [];
  try {
    templates = await window.stream32.listTemplates();
  } catch (error) {
    status.dataset.state = 'error';
    status.textContent = error.message;
    return;
  }

  list.replaceChildren();
  for (const template of templates) {
    const card = document.createElement('article');
    card.className = 'template-card';
    const title = document.createElement('h3');
    title.textContent = template.name;
    const desc = document.createElement('p');
    desc.className = 'helper';
    desc.textContent = template.description;
    const meta = document.createElement('span');
    meta.className = 'template-meta';
    meta.textContent = template.rows + '×' + template.cols + '  ·  ' + (template.keys?.length || 0) + ' 键  ·  ' + (template.source || '');
    const load = document.createElement('button');
    load.className = 'button button-secondary';
    load.type = 'button';
    load.textContent = '加载';
    load.addEventListener('click', async () => {
      if (!deviceSelect.value || !profileSelect.value) {
        status.dataset.state = 'error';
        status.textContent = '请先选择设备与配置组';
        return;
      }
      const profile = devices[deviceSelect.value]?.profiles?.[profileSelect.value];
      const page = profile?.pages?.[0];
      if (!page) {
        status.dataset.state = 'error';
        status.textContent = '配置组没有页面';
        return;
      }
      status.dataset.state = 'working';
      status.textContent = '正在加载 ' + template.name + '…';
      try {
        await window.stream32.loadTemplate(
          deviceSelect.value, profileSelect.value, template.id, page.rows, page.cols);
        status.dataset.state = 'ready';
        status.textContent = '已加载 ' + template.name + '，正在刷新…';
        // Reload the deck registry the same way initialize() does, then
        // repaint. There is no dedicated reloadDevice() method.
        const registry = await window.stream32.listDecks();
        deckController.devices = registry.devices;
        deckController.renderAll();
        await loadTemplateList();
      } catch (error) {
        status.dataset.state = 'error';
        status.textContent = error.message;
      }
    });
    card.append(title, desc, meta, load);
    list.append(card);
  }
  status.dataset.state = 'ready';
  status.textContent = templates.length + ' 个按键配置模板';
}

document.querySelector('#template-refresh')?.addEventListener('click', () => loadTemplateList());
window.addEventListener('stream32-ready', () => loadTemplateList());

function showUpdateStatus({ message, state }) {
  updateRow.dataset.state = state;
  updateStatus.textContent = message;
  updateReady ||= state === 'downloaded';
  checkUpdatesButton.textContent = updateReady
    ? 'Restart to update'
    : 'Check now';
  checkUpdatesButton.disabled = UPDATE_BUSY_STATES.has(state);
}

function renderUpdateChannels(pullRequestBuilds) {
  for (const option of [...updateChannelSelect.options]) {
    if (option.value.startsWith('pr')) {
      option.remove();
    }
  }

  const channels = updateSettings.developerMode ? [...pullRequestBuilds] : [];

  // A pull request channel outlives its builds once the pull request closes,
  // so keep the selection visible rather than letting the list go blank.
  if (
    updateSettings.updateChannel.startsWith('pr') &&
    !channels.some(({ channel }) => channel === updateSettings.updateChannel)
  ) {
    channels.push({
      channel: updateSettings.updateChannel,
      label: `${updateSettings.updateChannel} · no longer published`,
    });
  }

  for (const { channel, label } of channels) {
    const option = document.createElement('option');
    option.value = channel;
    option.textContent = label;
    updateChannelSelect.append(option);
  }

  updateChannelSelect.value = updateSettings.updateChannel;
  updateChannelSelect.disabled = false;
}

async function refreshPullRequestChannels() {
  let builds = [];

  if (updateSettings.developerMode) {
    try {
      builds = await window.stream32.listPullRequestBuilds();
    } catch (error) {
      showUpdateStatus({
        message: `Could not list pull request builds: ${error.message}`,
        state: 'error',
      });
    }
  }

  renderUpdateChannels(builds);
}

async function saveUpdateSettings(next) {
  const previousChannel = updateSettings.updateChannel;
  developerModeControl.disabled = true;
  updateChannelSelect.disabled = true;

  try {
    updateSettings = await window.stream32.setUpdateSettings(next);
  } catch (error) {
    showUpdateStatus({
      message: `Could not change update settings: ${error.message}`,
      state: 'error',
    });
  }

  developerModeControl.checked = updateSettings.developerMode;
  await refreshPullRequestChannels();
  developerModeControl.disabled = false;

  if (updateSettings.updateChannel !== previousChannel) {
    try {
      await window.stream32.checkForUpdates();
    } catch (error) {
      showUpdateStatus({
        message: `Update check failed: ${error.message}`,
        state: 'error',
      });
    }
  }
}

async function loadUpdateSettings() {
  try {
    const { developerMode, updateChannel, version } =
      await window.stream32.getUpdateSettings();

    updateSettings = { developerMode, updateChannel };
    developerModeControl.checked = developerMode;
    updateChannelHelp.textContent =
      `Running ${version}. Nightly builds carry unreleased changes from ` +
      'main and can be unstable.';
    await refreshPullRequestChannels();
  } catch (error) {
    showUpdateStatus({
      message: `Could not read update settings: ${error.message}`,
      state: 'error',
    });
  } finally {
    developerModeControl.disabled = false;
  }
}

developerModeControl.addEventListener('change', () =>
  saveUpdateSettings({
    developerMode: developerModeControl.checked,
    updateChannel: updateSettings.updateChannel,
  }),
);

updateChannelSelect.addEventListener('change', () =>
  saveUpdateSettings({
    developerMode: updateSettings.developerMode,
    updateChannel: updateChannelSelect.value,
  }),
);

async function loadAutoStartState() {
  try {
    autoStartControl.checked = await window.stream32.getAutoStart();
  } catch (error) {
    showUpdateStatus({
      message: `Could not read start-on-login setting: ${error.message}`,
      state: 'error',
    });
  } finally {
    autoStartControl.disabled = false;
  }
}

autoStartControl.addEventListener('change', async () => {
  autoStartControl.disabled = true;

  try {
    autoStartControl.checked = await window.stream32.setAutoStart(
      autoStartControl.checked,
    );
  } catch (error) {
    autoStartControl.checked = !autoStartControl.checked;
    showUpdateStatus({
      message: `Could not change start-on-login setting: ${error.message}`,
      state: 'error',
    });
  } finally {
    autoStartControl.disabled = false;
  }
});

const displayControls = [
  displayBrightnessControl,
  displayIdleControl,
  displayIdleCustomControl,
  sleepWhenLockedControl,
];
const displayIdlePresets = new Set(
  [...displayIdleControl.options].map((option) => option.value),
);

function setDisplayControlsDisabled(disabled) {
  for (const control of displayControls) {
    control.disabled = disabled;
  }
}

// Saved minutes that no preset offers are shown as the custom entry.
function showIdleTimeout(minutes) {
  const custom = !displayIdlePresets.has(String(minutes));
  displayIdleControl.value = custom ? 'custom' : String(minutes);
  displayIdleCustomField.hidden = !custom;

  // Seeded from a preset too, so switching to Custom keeps the current wait.
  if (minutes >= 1) {
    displayIdleCustomControl.value = String(minutes);
  }
}

async function loadDisplaySettings() {
  try {
    const settings = await window.stream32.getDisplaySettings();
    displayBrightnessControl.value = String(settings.brightnessPercent);
    showIdleTimeout(settings.idleTimeoutMinutes);
    sleepWhenLockedControl.checked = settings.sleepWhenLocked;
    deviceManager.setDefaultBrightness(settings.brightnessPercent);
    await deviceController.setMachineLocked(settings.machineLocked);
    await deviceController.setDisplayPolicy(settings);
  } catch (error) {
    showUpdateStatus({
      message: `Could not read display settings: ${error.message}`,
      state: 'error',
    });
  } finally {
    setDisplayControlsDisabled(false);
  }
}

async function saveDisplaySettings() {
  const custom = displayIdleControl.value === 'custom';

  if (custom && !displayIdleCustomControl.reportValidity()) {
    return;
  }

  setDisplayControlsDisabled(true);

  try {
    const settings = await window.stream32.setDisplaySettings({
      brightnessPercent: displayBrightnessControl.valueAsNumber,
      idleTimeoutMinutes: custom
        ? displayIdleCustomControl.valueAsNumber
        : Number(displayIdleControl.value),
      sleepWhenLocked: sleepWhenLockedControl.checked,
    });
    deviceManager.setDefaultBrightness(settings.brightnessPercent);
    await deviceController.setDisplayPolicy(settings);
  } catch (error) {
    showUpdateStatus({
      message: `Could not save display settings: ${error.message}`,
      state: 'error',
    });
  } finally {
    setDisplayControlsDisabled(false);
  }
}

displayBrightnessControl.addEventListener('change', saveDisplaySettings);
displayIdleControl.addEventListener('change', () => {
  displayIdleCustomField.hidden = displayIdleControl.value !== 'custom';
  return saveDisplaySettings();
});
displayIdleCustomControl.addEventListener('change', saveDisplaySettings);
sleepWhenLockedControl.addEventListener('change', saveDisplaySettings);

async function runSettingsTool(button, pendingText, operation, successText) {
  const previousText = button.textContent;
  button.disabled = true;
  button.textContent = pendingText;
  dataToolsStatus.dataset.state = 'idle';
  dataToolsStatus.textContent = '';

  try {
    const result = await operation();

    if (result === false || result?.saved === false || result?.restored === false) {
      dataToolsStatus.textContent = 'No changes were made.';
      return;
    }

    dataToolsStatus.dataset.state = 'ready';
    dataToolsStatus.textContent = successText;
  } catch (error) {
    dataToolsStatus.dataset.state = 'error';
    dataToolsStatus.textContent = error.message;
  } finally {
    button.disabled = false;
    button.textContent = previousText;
  }
}

backupExportButton.addEventListener('click', () =>
  runSettingsTool(
    backupExportButton,
    'Exporting…',
    () => window.stream32.exportBackup(),
    'Backup exported.',
  ),
);

backupRestoreButton.addEventListener('click', async () => {
  const confirmed = await deckController.openConfirmDialog({
    title: 'Restore backup',
    message:
      'Restore will replace all settings, decks, artwork, and user plugins. ' +
      'Stream32 saves a safety backup first, then restarts after the restore.',
    confirmLabel: 'Restore and restart',
  });

  if (!confirmed) {
    return;
  }

  runSettingsTool(
    backupRestoreButton,
    'Restoring…',
    () => window.stream32.restoreBackup(),
    'Backup restored. Restarting Stream32…',
  );
});

logsOpenButton.addEventListener('click', () =>
  runSettingsTool(
    logsOpenButton,
    'Opening…',
    () => window.stream32.openLogs(),
    'Logs folder opened.',
  ),
);

diagnosticsExportButton.addEventListener('click', () =>
  runSettingsTool(
    diagnosticsExportButton,
    'Exporting…',
    () => window.stream32.exportDiagnostics(),
    'Redacted diagnostics exported.',
  ),
);

checkUpdatesButton.addEventListener('click', async () => {
  const installing = updateReady;
  let installStarted = false;
  checkUpdatesButton.disabled = true;

  try {
    if (installing) {
      checkUpdatesButton.textContent = 'Restarting…';
      await window.stream32.installUpdate();
      installStarted = true;
    } else {
      await window.stream32.checkForUpdates();
    }
  } catch (error) {
    showUpdateStatus({
      message: `Update ${installing ? 'install' : 'check'} failed: ${error.message}`,
      state: 'error',
    });
  } finally {
    checkUpdatesButton.disabled =
      UPDATE_BUSY_STATES.has(updateRow.dataset.state) || installStarted;
  }
});

window.stream32.onUpdateStatus(showUpdateStatus);
loadAutoStartState();
loadUpdateSettings();

const deckController = new DeckController({
  api: window.stream32,
  document,
});
const deviceController = new DeviceController({
  api: window.stream32,
  deck: deckController,
  deckRuntime: deckController.runtime,
  document,
  serial: navigator.serial,
});
const deviceManager = new DeviceManager({
  deck: deckController,
  deviceController,
  document,
  showView,
});
const communityController = new CommunityController({
  api: window.stream32,
  document,
  onInstalled: (deviceId, device) => {
    deckController.adoptImportedDevice(
      deviceId,
      device,
      'Shared deck installed as a new profile.',
    );
    communityController.setDevices(deckController.devices);
  },
});
// Mirror device and session changes into the Device Manager view live.
deckController.onRender = () => deviceManager.render();
// Sync progress ticks once per image, far too often to rebuild the cards.
deckController.onSyncProgress = () => deviceManager.renderSyncProgress();
deviceManager.initialize().catch((error) => {
  showUpdateStatus({
    message: `Device manager setup failed: ${error.message}`,
    state: 'error',
  });
});

window.stream32.onMachineLockState((locked) => {
  deviceController.setMachineLocked(locked).catch((error) => {
    showUpdateStatus({
      message: `Could not update display lock state: ${error.message}`,
      state: 'error',
    });
  });
});

deckController.initialize().catch((error) => {
  const syncStatus = document.querySelector('#deck-sync-status');
  syncStatus.dataset.state = 'error';
  syncStatus.textContent =
    `Deck setup failed: ${error instanceof Error ? error.message : error}`;
});
loadDisplaySettings().finally(() => {
  deviceController.initialize().catch((error) => {
    const deviceStatus = document.querySelector('#device-status');
    deviceStatus.dataset.state = 'error';
    deviceStatus.textContent =
      `Device setup failed: ${error instanceof Error ? error.message : error}`;
  });
});
loadPluginCatalog();
