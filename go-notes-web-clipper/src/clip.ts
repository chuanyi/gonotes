export const CLIP_MARKER = 'GO_NOTES_CLIP_V1\n';
export const MAX_CLIP_BYTES = 8 * 1024 * 1024;

export interface PageClip {
  title: string;
  source: string;
  created: string;
  markdown: string;
}

export type ExtractionResult = { ok: true; clip: PageClip } | { ok: false; error: string };

export function localTimestamp(date = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  const offset = -date.getTimezoneOffset();
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}${offset >= 0 ? '+' : '-'}${pad(Math.floor(Math.abs(offset) / 60))}:${pad(Math.abs(offset) % 60)}`;
}

export function prepareTransfer(clip: PageClip, id = crypto.randomUUID(), target?: 'sticky') {
  if (!target && !clip.title.trim()) throw new Error('请填写笔记标题。');
  if (!clip.markdown.trim()) throw new Error('没有可发送的 Markdown 正文。');
  const url = new URL(clip.source);
  if (!['http:', 'https:'].includes(url.protocol)) throw new Error('仅支持 HTTP / HTTPS 网页。');
  const { title, source, created, markdown } = clip;
  const payload = { version: 1, id, title: title.trim(), source, created, markdown, ...(target ? { target } : {}) };
  const text = CLIP_MARKER + JSON.stringify(payload);
  if (new TextEncoder().encode(text).byteLength > MAX_CLIP_BYTES) {
    throw new Error('剪藏内容超过 8 MiB，请缩减正文后重试。');
  }
  return { text, uri: `go-notes://clip?clipboard=true&id=${encodeURIComponent(id)}` };
}

declare global {
  var __goNotesClipResult: ExtractionResult | undefined;
}
