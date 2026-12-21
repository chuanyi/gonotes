import { chromium } from 'playwright';
import { readFile } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const root = fileURLToPath(new URL('../', import.meta.url));
const executablePath = process.env.CHROME_PATH || [
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
].find(existsSync);
const server = await chromium.launchServer({
  headless: true,
  args: ['--disable-crashpad-for-testing'],
  ...(executablePath ? { executablePath } : {}),
});
const browser = await chromium.connect(server.wsEndpoint());
try {
  const svg = await readFile(path.join(root, 'assets/icon.svg'), 'utf8');
  for (const size of [16, 32, 48, 128]) {
    const page = await browser.newPage({ viewport: { width: size, height: size }, deviceScaleFactor: 1 });
    await page.setContent(`<style>html,body{margin:0;padding:0}svg{display:block;width:100vw;height:100vh}</style>${svg}`);
    await page.screenshot({ path: path.join(root, `assets/icon${size}.png`), omitBackground: true });
    await page.close();
  }
} finally {
  if (process.platform === 'win32') {
    execFileSync(path.join(process.env.SystemRoot || 'C:/Windows', 'System32/taskkill.exe'),
      ['/PID', String(server.process().pid), '/T', '/F'], { windowsHide: true, stdio: 'ignore' });
  }
  await server.kill();
  await browser.close();
}
console.log('Generated 16, 32, 48 and 128 px extension icons.');
