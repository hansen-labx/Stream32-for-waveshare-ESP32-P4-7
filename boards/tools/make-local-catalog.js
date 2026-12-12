// Emit a released-format catalog-v1.json from board.json + the built image.
// Stream32's desktop validates boardId against its catalog; this local
// catalog adds our custom Waveshare 7B board so the app will talk to it.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');

const boardsDir = path.resolve(__dirname, '..');
const boardDir = path.join(
  boardsDir,
  'waveshare-esp32-p4-wifi6-touch-lcd-7b',
);
const source = JSON.parse(fs.readFileSync(path.join(boardDir, 'board.json')));
const imageName = source.firmware.imageName;
const imagePath = path.join(boardsDir, 'dist', imageName);
const image = fs.readFileSync(imagePath);
const bootOffset = 0x2000; // ESP32-P4 bootloader magic offset

if (image[bootOffset] !== 0xe9) {
  throw new Error('not an Espressif image at 0x2000');
}

const board = {
  id: source.id,
  name: source.name,
  vendor: source.vendor,
  hardwareRevision: source.hardwareRevision,
  chip: source.chip,
  protocolVersion: source.protocolVersion,
  minimumDesktopVersion: source.minimumDesktopVersion,
  preferredFlashBaud: source.preferredFlashBaud,
  postFlashReset: source.postFlashReset,
  usbFilters: source.usbFilters,
  deck: source.deck,
  capabilities: source.capabilities,
  recoveryInstructions: source.recoveryInstructions,
  firmware: {
    version: source.firmware.version,
    images: [
      {
        assetName: imageName,
        offset: source.firmware.offset,
        size: image.length,
        sha256: crypto.createHash('sha256').update(image).digest('hex'),
      },
    ],
  },
};

const catalog = {
  schemaVersion: 1,
  generatedAt: new Date().toISOString(),
  boards: [board],
};
const output = path.join(boardsDir, 'dist', 'catalog-v1.json');
fs.writeFileSync(output, JSON.stringify(catalog, null, 2) + '\n');
console.log(`wrote ${output}`);
console.log(`sha256=${board.firmware.images[0].sha256}`);
