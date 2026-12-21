import { test, after } from 'node:test';
import assert from 'node:assert/strict';
import { chromium } from 'playwright';
import { readFile, mkdir } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { runInNewContext } from 'node:vm';
import { randomUUID } from 'node:crypto';

const root = fileURLToPath(new URL('../', import.meta.url));
const executablePath = process.env.CHROME_PATH || [
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
].find(existsSync);
const browserServer = await chromium.launchServer({
  headless: true,
  // Installed Windows Chrome can leave crash-reporting children holding the
  // debugging pipe open after Browser.close. Tests do not need crash reporting.
  args: ['--disable-crashpad-for-testing'],
  ...(executablePath ? { executablePath } : {}),
});
const browser = await chromium.connect(browserServer.wsEndpoint());
after(async () => {
  // Terminate only the owned browser process tree. The installed Windows
  // browsers in this environment hang during graceful shutdown after page use.
  if (process.platform === 'win32') {
    const owned = browserServer.process();
    if (owned.exitCode === null && owned.signalCode === null) {
      try {
        execFileSync(path.join(process.env.SystemRoot || 'C:/Windows', 'System32/taskkill.exe'),
          ['/PID', String(owned.pid), '/T', '/F'], { windowsHide: true, stdio: 'ignore' });
      } catch (error) {
        // Windows returns 128 when a process in the tree has already exited.
        // The Playwright kill below still waits for the owned browser to exit.
        if (error.status !== 128) throw error;
      }
    }
  }
  await browserServer.kill();
  await browser.close();
});
const article = `<html><head><meta charset="UTF-8"><title>测试文章</title></head><body><nav>站点导航</nav><article><h1>测试文章</h1>${'<p>这是文章正文，介绍本地优先的笔记工作流和浏览器剪藏。正文应被完整保留，并支持中文。</p>'.repeat(8)}<h2>示例代码</h2><pre><code>const hello = "world";</code></pre><p><a href="https://example.org/reference">参考资料</a></p></article></body></html>`;

async function extractedClip() {
  const page = await browser.newPage();
  await page.route('https://example.org/article', route => route.fulfill({ contentType: 'text/html', body: article }));
  await page.goto('https://example.org/article');
  const original = await page.locator('body').innerHTML();
  await page.addScriptTag({ path: path.join(root, 'dist/content.js') });
  const result = await page.evaluate(() => globalThis.__goNotesClipResult);
  assert.equal(result.ok, true, JSON.stringify(result));
  assert.equal(await page.locator('body').innerHTML(), original, 'Extraction must not mutate the page');
  await page.close();
  return result.clip;
}

test('extracts Chinese article into Markdown without changing the source DOM', async () => {
  const clip = await extractedClip();
  assert.equal(clip.title, '测试文章');
  assert.equal(clip.source, 'https://example.org/article');
  assert.match(clip.created, /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}[+-]\d{2}:\d{2}$/);
  assert.match(clip.markdown, /## 示例代码/);
  assert.match(clip.markdown, /const hello/);
  assert.match(clip.markdown, /\[参考资料\]\(https:\/\/example.org\/reference\)/);
  assert.doesNotMatch(clip.markdown, /<p>|站点导航/);
});

async function popup({ clip, url = 'https://example.org/article', clipboardFails = false, launchFails = false } = {}) {
  const page = await browser.newPage({ viewport: { width: 460, height: 720 } });
  await page.route('https://clipper.test/**', async route => {
    const name = new URL(route.request().url()).pathname.slice(1) || 'popup.html';
    const allowed = ['popup.html', 'popup.css', 'popup.js'];
    if (!allowed.includes(name)) return route.abort();
    await route.fulfill({ body: await readFile(path.join(root, 'dist', name)), contentType: name.endsWith('.html') ? 'text/html' : name.endsWith('.css') ? 'text/css' : 'text/javascript' });
  });
  await page.addInitScript(({ clip, url, clipboardFails, launchFails }) => {
    window.events = [];
    window.chrome = {
      tabs: {
        query: async () => [{ id: 7, url }],
        create: async ({ url }) => {
          window.events.push({ kind: 'launch', url });
          if (launchFails) throw new Error('Launch failed');
        },
      },
      scripting: { executeScript: async ({ files }) => files ? [] : [{ result: { ok: true, clip } }] },
    };
    Object.defineProperty(navigator, 'clipboard', { value: {
      writeText: async text => {
        if (clipboardFails) throw new Error('Clipboard denied');
        // Use a microtask to verify the caller awaits completion before launch.
        await Promise.resolve();
        window.events.push({ kind: 'clipboard', text });
      },
    } });
  }, { clip, url, clipboardFails, launchFails });
  await page.goto('https://clipper.test/popup.html');
  await page.waitForFunction(() => !document.querySelector('#send').disabled || document.querySelector('#status').dataset.error === 'true');
  return page;
}

test('popup sends edited content, clipboard first, with matching protocol ID', async () => {
  const page = await popup({ clip: await extractedClip() });
  const manifest = JSON.parse(await readFile(path.join(root, 'dist/manifest.json'), 'utf8'));
  assert.equal(manifest.name, 'GoNotes Web Clipper');
  assert.equal(manifest.action.default_title, manifest.name);
  assert.equal(await page.title(), manifest.name);
  assert.equal(await page.locator('header strong').textContent(), 'GoNotes');
  await page.locator('#title').fill('修改后的标题');
  await page.locator('#markdown').fill('# 修改后的正文\n\n中文内容');
  await page.locator('#send').click();
  await page.waitForFunction(() => document.querySelector('#status').textContent.includes('已请求打开'));
  const events = await page.evaluate(() => window.events);
  assert.deepEqual(events.map(e => e.kind), ['clipboard', 'launch']);
  assert.ok(events[0].text.startsWith('GO_NOTES_CLIP_V1\n'));
  const payload = JSON.parse(events[0].text.split('\n').slice(1).join('\n'));
  assert.equal(payload.version, 1);
  assert.equal(payload.title, '修改后的标题');
  assert.equal(payload.markdown, '# 修改后的正文\n\n中文内容');
  const uri = new URL(events[1].url);
  assert.equal(uri.protocol, 'go-notes:');
  assert.equal(uri.hostname, 'clip');
  assert.equal(uri.searchParams.get('id'), payload.id);
  assert.equal(uri.searchParams.get('clipboard'), 'true');
  assert.equal(uri.searchParams.has('content'), false);
  await mkdir(path.join(root, 'test-results'), { recursive: true });
  await page.screenshot({ path: path.join(root, 'test-results/popup.png') });
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.screenshot({ path: path.join(root, 'test-results/popup-dark.png') });
  await page.close();
});

test('clipboard failure prevents protocol launch and allows retry', async () => {
  const page = await popup({ clip: await extractedClip(), clipboardFails: true });
  await page.locator('#send').click();
  await page.waitForFunction(() => document.querySelector('#status').dataset.error === 'true');
  assert.deepEqual(await page.evaluate(() => window.events), []);
  assert.equal(await page.locator('#send').isEnabled(), true);
  await page.close();
});

test('restricted page fails without enabling send', async () => {
  const page = await popup({ url: 'chrome://extensions' });
  assert.equal(await page.locator('#send').isDisabled(), true);
  assert.equal(await page.locator('#status').textContent(), '该网页无法剪藏');
  assert.equal(await page.locator('#status').getAttribute('role'), 'alert');
  assert.equal(await page.locator('main').isVisible(), false);
  await page.close();
});

test('empty edits disable send and oversized payload never touches clipboard', async () => {
  const page = await popup({ clip: await extractedClip() });
  await page.locator('#title').fill('   ');
  assert.equal(await page.locator('#send').isDisabled(), true);
  await page.locator('#title').fill('大文章');
  await page.evaluate(() => {
    const input = document.querySelector('#markdown');
    input.value = '中'.repeat(3 * 1024 * 1024);
    input.dispatchEvent(new Event('input'));
    document.querySelector('#send').click();
  });
  await page.waitForFunction(() => document.querySelector('#status').dataset.error === 'true');
  assert.match(await page.locator('#status').textContent(), /8 MiB/);
  assert.deepEqual(await page.evaluate(() => window.events), []);
  await page.close();
});

test('launch errors report copied content without claiming saved', async () => {
  const page = await popup({ clip: await extractedClip(), launchFails: true });
  await page.locator('#send').click();
  await page.waitForFunction(() => document.querySelector('#status').dataset.error === 'true');
  assert.match(await page.locator('#status').textContent(), /内容已复制/);
  assert.equal((await page.evaluate(() => window.events)).length, 2);
  await page.close();
});


async function loadSelectionWorker(copyResult = true) {
  const events = [];
  const listeners = {};
  const chrome = {
    contextMenus: {
      create: item => events.push({ item }),
      removeAll: next => next(),
      onClicked: { addListener: fn => { listeners.click = fn; } },
    },
    runtime: {
      onInstalled: { addListener: fn => { listeners.install = fn; } },
      getURL: ref => 'chrome-extension://fixture/'+ref,
      getContexts: async () => [],
      ContextType: { OFFSCREEN_DOCUMENT: 'OFFSCREEN_DOCUMENT' },
      sendMessage: async message => {
        events.push({ clipboard: message });
        return copyResult;
      },
    },
    offscreen: {
      Reason: { CLIPBOARD: 'CLIPBOARD' },
      createDocument: async options => { events.push({ open: options }); },
      closeDocument: async () => { events.push({ close: true }); },
    },
    tabs: { create: async tab => { events.push({ tab }); } },
  };
  runInNewContext(await readFile(path.join(root, 'dist', 'background.js'), 'utf8'), {
    chrome, crypto: { randomUUID }, URL, TextEncoder,
    console: { error: (...args) => events.push({ error: args }) },
  });
  return { events, listeners };
}

test('selection-only context menu saves the exact selection and the source frame', async () => {
  const { events, listeners } = await loadSelectionWorker();
  listeners.install();
  const item = events.shift().item;
  assert.equal(item.title, '添加到GoNotes便签');
  assert.deepEqual(Array.from(item.contexts), ['selection']);
  assert.deepEqual(Array.from(item.documentUrlPatterns), ['http://*/*', 'https://*/*']);
  listeners.click({ menuItemId: item.id, selectionText: '  ', pageUrl: 'https://example.org' });
  listeners.click({ menuItemId: item.id, selectionText: '不可访问', pageUrl: 'chrome://extensions' });
  listeners.click({ menuItemId: 'unrelated', selectionText: 'irrelevant', pageUrl: 'https://example.org' });
  listeners.click({ menuItemId: item.id, selectionText: '选区\n#项目', pageUrl: 'https://example.org', frameUrl: 'https://example.org/frame' });
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(events.map(e => Object.keys(e)[0]), ['open', 'clipboard', 'tab', 'close']);
  assert.equal(events[0].open.url, 'offscreen.html');
  const payload = JSON.parse(events[1].clipboard.text.slice('GO_NOTES_CLIP_V1\n'.length));
  assert.equal(payload.markdown, '选区\n#项目');
  assert.equal(payload.source, 'https://example.org/frame');
  assert.equal(payload.target, 'sticky');
  assert.equal(payload.title, '');
  assert.equal(new URL(events[2].tab.url).searchParams.get('id'), payload.id);
});

test('clipboard failure closes the offscreen page without launching GoNotes', async () => {
  const { events, listeners } = await loadSelectionWorker(false);
  listeners.click({ menuItemId: 'go-notes-sticky-selection', selectionText: '选区', pageUrl: 'https://example.org' });
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(events.map(e => Object.keys(e)[0]), ['open', 'clipboard', 'close', 'error']);
});
