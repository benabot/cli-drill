// Replay PTY frames in a terminal that retains normal-buffer reflow/scrollback.
// Test-only dependency, installed in a temporary prefix (no app dependency).
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { Terminal } = require('@xterm/headless');

const banner = fs.readFileSync(path.join(__dirname, '../docs/assets/brand/clisati-ascii.txt'), 'ascii').trimEnd().split('\n');
const palette = {
  rgb: {
    light: [0x0E7490, 0x087E97, 0x047857, 0x0F766E, 0x4F46E5, 0x9333EA, 0xA21CAF],
    dark: [0x22D3EE, 0x67E8F9, 0x6EE7B7, 0x2DD4BF, 0x818CF8, 0xC084FC, 0xE879F9],
  },
  ansi256: { light: [30, 31, 29, 30, 61, 91, 127], dark: [45, 123, 121, 44, 105, 177, 213] },
  ansi16: { light: [6, 4, 2, 6, 4, 5, 5], dark: [14, 6, 10, 6, 12, 13, 13] },
};

function visible(terminal) {
  const buffer = terminal.buffer.active;
  return Array.from({ length: terminal.rows }, (_, index) =>
    buffer.getLine(buffer.viewportY + index)?.translateToString(true, 0, terminal.cols) || ''
  ).join('\n');
}

const write = (terminal, data) => new Promise(resolve => terminal.write(data, resolve));

function contrastOnWhite(rgb) {
  const [r, g, b] = [rgb >> 16, (rgb >> 8) & 255, rgb & 255].map(channel => {
    const srgb = channel / 255;
    return srgb <= 0.04045 ? srgb / 12.92 : ((srgb + 0.055) / 1.055) ** 2.4;
  });
  return 1.05 / (0.2126 * r + 0.7152 * g + 0.0722 * b + 0.05);
}

function checkBanner(terminal, screen, file) {
  const [, profile, theme] = path.basename(file, '.json').split('-');
  const lines = screen.split('\n').map(line => line.trimEnd());
  const first = lines.indexOf(`  ${banner[0]}`);
  assert.ok(first >= 0, `${file}: first line of Slant Spectrum missing`);
  assert.deepEqual(lines.slice(first, first + banner.length), banner.map(line => line && `  ${line}`));

  const buffer = terminal.buffer.active;
  function checkCell(row, column, index, bold) {
    const cell = buffer.getLine(buffer.viewportY + first + row).getCell(column + 2);
    assert.ok(cell.isBgDefault(), `${file}: logo overrides terminal background`);
    assert.ok(!cell.isBlink(), `${file}: logo blinks`);
    if (profile === 'mono' || index === undefined) {
      assert.ok(cell.isFgDefault(), `${file}: unexpected foreground at ${row}:${column}`);
      return;
    }
    const colors = palette[profile][theme];
    assert.ok(profile === 'rgb' ? cell.isFgRGB() : cell.isFgPalette(), `${file}: wrong color profile`);
    assert.equal(cell.getFgColor(), colors[index], `${file}: wrong foreground at ${row}:${column}`);
    if (profile === 'rgb' && theme === 'light') {
      assert.ok(contrastOnWhite(cell.getFgColor()) >= 4.5, `${file}: banner contrast below 4.5:1`);
    }
    assert.equal(Boolean(cell.isBold()), bold, `${file}: wrong weight at ${row}:${column}`);
  }

  for (const [row, line] of banner.slice(0, 5).entries()) {
    for (let column = 0; column < line.length; column++) {
      checkCell(row, column, Math.floor(column / 6), true);
    }
  }
  checkCell(6, 0, 2, false);
  for (let column = 1; column < banner[6].length - 1; column++) {
    checkCell(6, column);
  }
  checkCell(6, banner[6].length - 1, 6, false);
}

function checkHomeMenu(terminal, screen, file, french) {
  const [, profile, theme] = path.basename(file, '.json').split('-');
  const lines = screen.split('\n');
  const heading = lines.findIndex(line => line.trim() === 'Actions');
  const selected = lines.findIndex(line => line.includes(french ? 'Commencer' : 'Start training'));
  const normal = lines.findIndex(line => line.includes(french ? 'Parcourir les chapitres' : 'Browse chapters'));
  assert.ok(heading >= 0 && selected >= 0 && normal >= 0, `${file}: incomplete home menu`);
  assert.match(lines[selected], /^\s*│ /);

  const buffer = terminal.buffer.active;
  // Each pair gives the palette index and its sRGB value on a standard xterm palette.
  for (const [row, column, light, dark] of [
    [heading, 4, [23, 0x005F5F], 86],
    [selected, 4, [90, 0x870087], 213],
    [selected + 1, 4, [91, 0x8700AF], 177],
    [selected, 2, [91, 0x8700AF], 177],
    [normal, 4, [235, 0x262626], 252],
    [normal + 1, 4, [240, 0x585858], 244],
  ]) {
    const cell = buffer.getLine(buffer.viewportY + row).getCell(column);
    assert.ok(cell.isBgDefault(), `${file}: home menu overrides terminal background`);
    if (profile === 'mono') {
      assert.ok(cell.isFgDefault(), `${file}: home menu ignores NO_COLOR`);
    } else if (profile === 'ansi16') {
      assert.ok(cell.isFgPalette() && cell.getFgColor() < 16, `${file}: invalid 16-color menu foreground`);
    } else {
      assert.ok(cell.isFgPalette(), `${file}: invalid menu foreground`);
      assert.equal(cell.getFgColor(), theme === 'light' ? light[0] : dark, `${file}: wrong menu foreground at ${row}:${column}`);
      if (theme === 'light') {
        assert.ok(contrastOnWhite(light[1]) >= 4.5, `${file}: menu contrast below 4.5:1`);
      }
    }
  }
}

async function replay(file) {
  const options = { cols: 80, rows: 24, allowProposedApi: true, scrollback: 1000 };
  const french = path.basename(file).startsWith('fr-');
  const title = french ? 'Premiers pas Unix' : 'Unix first steps';
  const terminal = new Terminal(options);
  const shell = new Terminal(options);
  // Start below existing shell output rather than on a pristine screen.
  const previous = 'synthetic shell output\r\n'.repeat(30) + 'shell> ';
  await write(terminal, previous);
  await write(shell, previous);
  try {
    for (const event of JSON.parse(fs.readFileSync(file, 'utf8'))) {
      if (event.resize) {
        terminal.resize(...event.resize);
        shell.resize(...event.resize);
      }
      if (!event.output) continue;
      await write(terminal, Buffer.from(event.output, 'base64'));
      const screen = visible(terminal);
      fs.writeFileSync(`${file}.${event.label}.txt`, screen);
      if (event.label.startsWith('home')) {
        assert.match(screen, french ? /Commencer/ : /Start training/);
        if (event.label === 'home') checkHomeMenu(terminal, screen, file, french);
        if (['home', 'home-minimum-full-width', 'home-expanded', 'home-return'].includes(event.label)) {
          checkBanner(terminal, screen, file);
        } else {
          assert.ok(!screen.includes(banner[0]), `${file}: full logo did not fit`);
          assert.equal(screen.includes('> CLISATI_'), event.label !== 'home-navigation');
          assert.equal(screen.includes('Make your terminal second nature.'), event.label === 'home-compact-with-slogan');
        }
      }
      if (event.label === 'detail' || event.label === 'detail-return') {
        assert.match(screen, /My session|Ma séance/, `${file}: chapter detail missing`);
      }
      if (event.label.startsWith('training') ||
          ['feedback', 'feedback-resize', 'feedback-top', 'feedback-wide'].includes(event.label)) {
        const titles = screen.split('\n').filter(line => line.includes(title));
        assert.equal(titles.length, 1,
          `${file} ${event.label}: stale titles in visible terminal:\n${screen}`);
        assert.match(screen, /Question/, `${file} ${event.label}: exercise missing`);
      }
      if (event.label.startsWith('feedback')) {
        const flat = screen.replace(/\s+/gu, ' ');
        if (event.label === 'feedback-bottom') {
          assert.match(flat, french ? /liens symboliques\./u : /symbolic links are involved\./u, `${file}: explanation end is inaccessible`);
        } else {
          assert.match(flat, /Correct\./u, `${file}: answer feedback is inaccessible`);
        }
      }
      if (event.label === 'exit') {
        assert.equal(screen, visible(shell), `${file}: shell screen was not restored`);
        assert.equal(terminal.buffer.active.type, 'normal', `${file}: still in TUI buffer`);
      }
    }
    console.log(`OK ${file}: banner, home and exercise resizing, feedback paging, shell restored`);
  } finally {
    terminal.dispose();
    shell.dispose();
  }
}

(async () => {
  for (const file of process.argv.slice(2)) await replay(file);
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
