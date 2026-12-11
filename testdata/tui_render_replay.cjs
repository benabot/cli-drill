// Replay PTY frames in a terminal that retains normal-buffer reflow/scrollback.
// Test-only dependency, installed in a temporary prefix (no app dependency).
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { Terminal } = require('@xterm/headless');

function visible(terminal) {
  const buffer = terminal.buffer.active;
  return Array.from({ length: terminal.rows }, (_, index) =>
    buffer.getLine(buffer.viewportY + index)?.translateToString(true, 0, terminal.cols) || ''
  ).join('\n');
}

const write = (terminal, data) => new Promise(resolve => terminal.write(data, resolve));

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
      if (event.label === 'home') {
        assert.match(screen, /^\s*Clisati\s*$/m, `${file}: Clisati home title missing`);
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
    console.log(`OK ${file}: one exercise frame through resize/reflow, feedback paging, shell restored`);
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
