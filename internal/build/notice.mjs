// NOTICE の版とライセンス文を、同梱物に合わせて更新する。
// 使い方: node notice.mjs <@plantuml/core のフォルダー> <quickjs のフォルダー> <themes.js> <NOTICE>
//
// 条文が変わったときや、テーマの作者、Viz.js の同梱物が増えたときは、人の確認が必要なのでエラーにする。
import { execFileSync } from 'node:child_process';
import { readFileSync, writeFileSync } from 'node:fs';

const [core, quickjs, themes, noticePath] = process.argv.slice(2);
const read = (path) => readFileSync(path, 'utf8');
const download = (url) => execFileSync('curl', ['-fsSL', '--retry', '3', url], { encoding: 'utf8' });
const find = (text, re, what) => {
  const m = re.exec(text);
  if (!m) throw new Error(`${what} not found`);
  return m[1];
};
const words = (text) => text.split(/\s+/).join(' ');
// 著作権表示の年や名前を除いた条文
const terms = (text) => words(text.replace(/^.*(copyright (\(c\)|©|\d)|\(c\) copyright).*$/gim, '').trim());
const clean = (text) => text.replace(/[ \t\r]+$/gm, '').trim();

// 1.2026.10 で同梱した「作者 | ライセンス」。増えたら NOTICE を見直してから、ここに足す
const KNOWN_THEMES = new Set([
  'Bharat Rajagopalan | ',
  'Brett Schwarz | MIT',
  'Denis Bondarenko feat Matthew Leather | ',
  'KingPlus-lang | MIT',
  'Matthew Leather | ',
  'The-Lum | ',
  '[Drakemor](https://github.com/Drakemor) | MIT',
  '[future-architect](https://github.com/future-architect) | Apache License, Version 2.0',
]);
const themesText = read(themes);
let count = 0;
for (const [, name, json] of themesText.matchAll(/^g\.PLANTUML_THEMES\["(.*?)"\]=(".*");?\s*$/gm)) {
  const text = JSON.parse(json);
  const field = (key) => new RegExp(`^${key}:[ \\t]*(.*)$`, 'm').exec(text)?.[1].trim() ?? '';
  const key = `${field('author')} | ${field('license')}`;
  if (!KNOWN_THEMES.has(key)) throw new Error(`theme ${name} is not covered by NOTICE: ${key}`);
  count++;
}
// 書式が変わって上の確認から漏れたテーマがあれば止める
const assigned = themesText.match(/PLANTUML_THEMES\s*(\[[^\]]*\]|\.\w+)\s*=/g)?.length ?? 0;
if (count === 0 || count !== assigned) throw new Error(`checked ${count} of ${assigned} themes`);

const plantuml = JSON.parse(read(`${core}/package.json`)).version;
const vizText = read(`${core}/viz-global.js`);
const viz = find(vizText, /^Viz\.js (\d+\.\d+\.\d+)$/m, 'Viz.js version');
const bundled = find(vizText, /contains other software in object code form:\s*([^]*?)\*\//, 'the software in Viz.js');
const names = bundled.trim().split('\n').map((line) => line.trim().split(' ')[0]).join(', ');
if (names !== 'Graphviz, Expat') throw new Error(`Viz.js contains other software than NOTICE lists: ${names}`);
const vizRepo = `https://raw.githubusercontent.com/mdaines/viz-js/release-viz-${viz}`;
const dockerfile = download(`${vizRepo}/packages/viz/backend/Dockerfile`);
const graphviz = find(dockerfile, /\/graphviz-(\d+\.\d+\.\d+)\.tar/, 'Graphviz version');
const expat = find(dockerfile, /\/expat-(\d+\.\d+\.\d+)\.tar/, 'Expat version');

const RULE = '='.repeat(80) + '\n';
const LINE = '-'.repeat(80) + '\n';
const sections = read(noticePath).split(RULE);

// name で始まる節の見出しの版と、ライセンス文を差し替える
function update(name, version, license) {
  const found = sections.flatMap((s, i) => (s.split('\n')[0].replace(/ \d[\d.]*$/, '') === name ? [i] : []));
  if (found.length !== 1) throw new Error(`NOTICE: expected one section for ${name}, got ${found.length}`);
  const [i] = found;
  const at = sections[i].indexOf(LINE) + LINE.length;
  let head = sections[i].slice(0, at);
  const old = clean(sections[i].slice(at));
  license = clean(license);
  if (words(license) === words(old)) license = old; // 改行位置だけの違いは無視する
  if (terms(license) !== terms(old)) {
    throw new Error(`the license of ${name} has changed; review it and update NOTICE by hand`);
  }
  if (version) head = head.replace(/^.*$/m, `${name} ${version}`).replace(/\(tag [\d.]+\)/, `(tag ${version})`);
  sections[i] = `${head}\n${license}\n\n`;
}

update('PlantUML', plantuml, read(`${core}/LICENSE`));
update('quickjs-ng', '', read(`${quickjs}/LICENSE`));
update('Viz.js', viz, download(`${vizRepo}/LICENSE`));
update('Graphviz', graphviz, download(`https://gitlab.com/graphviz/graphviz/-/raw/${graphviz}/LICENSE`));
update('Expat', '', download(`https://raw.githubusercontent.com/libexpat/libexpat/R_${expat.replaceAll('.', '_')}/COPYING`));
writeFileSync(noticePath, sections.join(RULE));
