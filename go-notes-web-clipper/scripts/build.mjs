import { build } from 'esbuild';
import { mkdir, copyFile, readFile, writeFile, readdir } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const root = fileURLToPath(new URL('../', import.meta.url));
const dist = path.join(root, 'dist');
await mkdir(dist, { recursive: true });
const result = await build({
  absWorkingDir: root,
  entryPoints: ['src/popup.ts', 'src/content.ts', 'src/background.ts', 'src/offscreen.ts'],
  outdir: dist,
  bundle: true,
  format: 'iife',
  platform: 'browser',
  target: 'chrome120',
  minify: true,
  legalComments: 'eof',
  metafile: true,
});
for (const [from, to] of [['manifest.json', 'manifest.json'], ['src/popup.html', 'popup.html'], ['src/popup.css', 'popup.css'], ['src/offscreen.html', 'offscreen.html']]) {
  await copyFile(path.join(root, from), path.join(dist, to));
}
await mkdir(path.join(dist, 'icons'), { recursive: true });
for (const size of [16, 32, 48, 128]) {
  await copyFile(path.join(root, `assets/icon${size}.png`), path.join(dist, `icons/icon${size}.png`));
}
// Include licenses for every npm package that actually reaches the browser bundle.
const packages = new Set();
for (const input of Object.keys(result.metafile.inputs)) {
  const pieces = input.replaceAll('\\', '/').split('/');
  const index = pieces.lastIndexOf('node_modules');
  if (index < 0) continue;
  const end = index + (pieces[index + 1].startsWith('@') ? 3 : 2);
  packages.add(pieces.slice(0, end).join('/'));
}
const notices = [];
for (const directory of [...packages].sort()) {
  const packageRoot = path.join(root, directory);
  const pkg = JSON.parse(await readFile(path.join(packageRoot, 'package.json'), 'utf8'));
  notices.push(`${pkg.name} ${pkg.version} (${pkg.license || 'see license below'})`);
  const files = (await readdir(packageRoot)).filter(name => /^(licen[sc]e|copying|notice)(\.|$)/i.test(name));
  if (!files.length) throw new Error(`Missing license file for bundled package ${pkg.name}`);
  for (const file of files) notices.push(await readFile(path.join(packageRoot, file), 'utf8'));
}
await writeFile(path.join(dist, 'THIRD_PARTY_NOTICES.txt'), notices.join('\n\n--------------------\n\n'));
console.log(`Built unpacked Chrome extension: ${dist}`);
