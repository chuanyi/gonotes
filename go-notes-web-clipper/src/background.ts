import { localTimestamp, prepareTransfer } from './clip';

const menuID = 'go-notes-sticky-selection';
const clipboardPage = 'offscreen.html';

chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.removeAll(() => {
    chrome.contextMenus.create({
      id: menuID,
      title: '添加到GoNotes便签',
      contexts: ['selection'],
      documentUrlPatterns: ['http://*/*', 'https://*/*'],
    });
  });
});

let pending = Promise.resolve();

chrome.contextMenus.onClicked.addListener(info => {
  if (info.menuItemId !== menuID || !info.selectionText?.trim()) return;
  const source = [info.frameUrl, info.pageUrl].find(url => /^https?:\/\//i.test(url || ''));
  if (!source) return;
  const selection = info.selectionText;
  const created = localTimestamp();
  pending = pending.then(async () => {
    const transfer = prepareTransfer({ title: '', source, created, markdown: selection }, undefined, 'sticky');
    const documentUrl = chrome.runtime.getURL(clipboardPage);
    const contexts = await chrome.runtime.getContexts({ contextTypes: [chrome.runtime.ContextType.OFFSCREEN_DOCUMENT], documentUrls: [documentUrl] });
    if (!contexts.length) {
      await chrome.offscreen.createDocument({
        url: clipboardPage,
        reasons: [chrome.offscreen.Reason.CLIPBOARD],
        justification: '将用户右键选中的文本通过剪贴板交给 GoNotes。',
      });
    }
    try {
      const copied = await chrome.runtime.sendMessage({ type: 'go-notes-copy-selection', text: transfer.text });
      if (copied !== true) throw new Error('无法写入系统剪贴板');
      await chrome.tabs.create({ url: transfer.uri });
    } finally {
      await chrome.offscreen.closeDocument();
    }
  }).catch(error => {
    console.error('GoNotes 选区剪藏失败', error);
  });
});
