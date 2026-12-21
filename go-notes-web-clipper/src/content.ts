import Defuddle from 'defuddle/full';
import { localTimestamp, type ExtractionResult } from './clip';

function extract(): ExtractionResult {
  try {
    // Parse a clone so extraction never rewrites the user's page.
    const doc = document.cloneNode(true) as Document;
    const result = new Defuddle(doc, { url: location.href, markdown: true, useAsync: false }).parse();
    const markdown = result.content.trim();
    if (!markdown) return { ok: false, error: '未提取到正文，此页面可能不适合文章剪藏。' };
    return { ok: true, clip: {
      title: result.title?.trim() || document.title.trim() || 'Untitled',
      source: location.href,
      created: localTimestamp(),
      markdown,
    } };
  } catch {
    return { ok: false, error: '网页正文提取失败，请刷新页面后重试。' };
  }
}

globalThis.__goNotesClipResult = extract();
