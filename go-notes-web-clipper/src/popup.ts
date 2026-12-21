import { prepareTransfer, type ExtractionResult, type PageClip } from './clip';

const title = document.querySelector<HTMLInputElement>('#title')!;
const source = document.querySelector<HTMLAnchorElement>('#source')!;
const created = document.querySelector<HTMLTimeElement>('#created')!;
const markdown = document.querySelector<HTMLTextAreaElement>('#markdown')!;
const send = document.querySelector<HTMLButtonElement>('#send')!;
const status = document.querySelector<HTMLParagraphElement>('#status')!;
const count = document.querySelector<HTMLSpanElement>('#count')!;
let clip: PageClip | undefined;
let sending = false;

function setStatus(message: string, error = false) {
  status.textContent = message;
  status.dataset.error = String(error);
}

function refresh() {
  count.textContent = `${markdown.value.length.toLocaleString()} 字符`;
  send.disabled = !clip || sending || !title.value.trim() || !markdown.value.trim();
}

async function initialize() {
  try {
    const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
    if (!tab?.id || !tab.url || !/^https?:\/\//i.test(tab.url)) {
      throw new Error('请在普通 HTTP / HTTPS 网页上打开插件。');
    }
    await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ['content.js'] });
    const [response] = await chrome.scripting.executeScript({
      target: { tabId: tab.id },
      func: () => {
        const result = globalThis.__goNotesClipResult;
        delete globalThis.__goNotesClipResult;
        return result;
      },
    });
    const result = response?.result as ExtractionResult | undefined;
    if (!result) throw new Error('未收到页面内容，请重新打开插件。');
    if (!result.ok) throw new Error(result.error);
    clip = result.clip;
    // A redirect may have occurred during injection; only expose safe web links.
    if (!/^https?:\/\//i.test(clip.source)) throw new Error('当前页面不支持剪藏。');
    title.value = clip.title;
    source.textContent = clip.source;
    source.href = clip.source;
    source.title = clip.source;
    created.textContent = clip.created.replace('T', ' ');
    created.dateTime = clip.created;
    markdown.value = clip.markdown;
    title.disabled = markdown.disabled = false;
    setStatus('');
    refresh();
  } catch {
    clip = undefined;
    document.body.dataset.unavailable = 'true';
    status.setAttribute('role', 'alert');
    setStatus('该网页无法剪藏', true);
    refresh();
  }
}

send.addEventListener('click', async () => {
  if (!clip || sending) return;
  sending = true;
  refresh();
  let copied = false;
  try {
    const transfer = prepareTransfer({ ...clip, title: title.value, markdown: markdown.value });
    // Await the write before launching the protocol handler; never launch on failure.
    await navigator.clipboard.writeText(transfer.text);
    copied = true;
    // Keep the source page intact. The temporary tab also gives Chrome a surface
    // for its external-application confirmation; no clipboard content enters the URI.
    await chrome.tabs.create({ url: transfer.uri });
    setStatus('已请求打开 GoNotes；如有提示请允许。保存结果请查看接收端。');
  } catch (error) {
    setStatus(copied
      ? '内容已复制，但无法唤起 GoNotes。请检查自定义协议是否已注册。'
      : (error instanceof Error ? `发送失败：${error.message}` : '剪贴板写入失败，请重试。'), true);
  } finally {
    sending = false;
    refresh();
  }
});

title.addEventListener('input', refresh);
markdown.addEventListener('input', refresh);
void initialize();
