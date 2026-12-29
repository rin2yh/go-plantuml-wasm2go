// plantuml.js が使う範囲だけの DOM 代替。
globalThis.window = globalThis;
const timers = new Map(); // 時計は使わず、予定の早い順に待たずに動かす
let lastTimer = 0;
let now = 0;
globalThis.setTimeout = (f, ms = 0, ...args) => {
  timers.set(++lastTimer, { at: now + ms, run: () => f(...args) });
  return lastTimer;
};
globalThis.clearTimeout = (id) => { timers.delete(id); };
globalThis.console ??= { log() {}, info() {}, warn() {}, error() {} };

// 文字の計測。寸法は Arial / Helvetica 相当で、表にない全角文字は 1em とする。
const EM = 2048;
const WIDE = /[\u1100-\u115f\u2e80-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe6f\uff01-\uff60\uffe0-\uffe6\u{1f000}-\u{3ffff}]/u;
function measure(text, family, size, bold) {
  const mono = /mono|courier/i.test(family);
  const face = __metrics[(mono ? 'mono' : 'sans') + (bold ? 'Bold' : '')];
  let width = 0, top = -Infinity, bottom = Infinity;
  for (const ch of text) {
    const m = face.glyphs[ch.codePointAt(0)] ?? (/\p{M}/u.test(ch) ? [0, 0, 0] : [WIDE.test(ch) ? EM : EM / 2, 1800, -250]);
    width += m[0];
    if (m[1] !== m[2]) { top = Math.max(top, m[1]); bottom = Math.min(bottom, m[2]); }
  }
  const k = size / EM;
  if (top === -Infinity) top = bottom = 0;
  // ブラウザはフォントの上下幅を整数 px に丸める。
  return { width: width * k, top: top * k, bottom: -bottom * k,
    ascent: Math.round(face.ascent * k), descent: Math.round(face.descent * k) };
}
const isBold = (w) => /bold/.test(w) || +w >= 600;

const escapeXML = (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
class Text {
  constructor(data) { this.nodeType = 3; this.textContent = this.nodeValue = String(data); }
  get outerHTML() { return escapeXML(this.textContent); }
}
class ProcessingInstruction {
  constructor(target, data) { this.nodeType = 7; this.nodeName = target; this.data = data; this.textContent = ''; }
  get outerHTML() { return `<?${this.nodeName} ${this.data}?>`; }
}
class Element {
  constructor(name) {
    this.nodeType = 1;
    this.nodeName = this.tagName = name;
    this.childNodes = [];
    this.attrs = new Map();
    this.style = {};
    this.parentNode = null;
  }
  get ownerDocument() { return document; }
  get children() { return this.childNodes; }
  get firstChild() { return this.childNodes[0] ?? null; }
  get lastChild() { return this.childNodes.at(-1) ?? null; }
  appendChild(c) { return this.insertBefore(c, null); }
  insertBefore(c, ref) {
    c.parentNode?.removeChild(c);
    c.parentNode = this;
    const i = ref ? this.childNodes.indexOf(ref) : -1;
    if (i < 0) this.childNodes.push(c); else this.childNodes.splice(i, 0, c);
    return c;
  }
  removeChild(c) {
    const i = this.childNodes.lastIndexOf(c);
    if (i >= 0) this.childNodes.splice(i, 1);
    c.parentNode = null;
    return c;
  }
  getAttribute(k) { return this.attrs.get(k) ?? null; }
  hasAttribute(k) { return this.attrs.has(k); }
  setAttribute(k, v) { this.attrs.set(k, String(v)); }
  setAttributeNS(ns, k, v) {
    const [prefix, local] = k.split(':');
    if (local && prefix !== 'xmlns' && prefix !== 'xml') this.setAttribute(`xmlns:${prefix}`, ns);
    this.setAttribute(k, v);
  }
  removeAttribute(k) { this.attrs.delete(k); }
  get textContent() { return this.childNodes.map((c) => c.textContent).join(''); }
  set textContent(s) { this.childNodes = s === '' ? [] : [new Text(s)]; }
  measure() {
    return measure(this.textContent, this.getAttribute('font-family') ?? '',
      parseFloat(this.getAttribute('font-size') ?? 16), isBold(this.getAttribute('font-weight') ?? ''));
  }
  getBBox() {
    const m = this.measure();
    return { x: 0, y: -m.ascent, width: m.width, height: m.ascent + m.descent };
  }
  // <canvas>。使われるのは、文字の計測と、スプライトの画素を PNG にする処理だけ。
  // font は「太さ サイズpx 書体」の形で渡される。
  getContext() {
    return {
      font: '',
      createImageData: (width, height) => ({ width, height, data: new Uint8ClampedArray(width * height * 4) }),
      putImageData: (image) => { this.image = image; },
      measureText(s) {
        const [, style, size, family] = /^(.*?)([\d.]+)px\s*(.*)$/.exec(this.font);
        const m = measure(s, family, +size, isBold(style.trim()));
        return { width: m.width, actualBoundingBoxAscent: m.top, actualBoundingBoxDescent: m.bottom,
          fontBoundingBoxAscent: m.ascent, fontBoundingBoxDescent: m.descent };
      },
    };
  }
  toDataURL() { return __png(this.image.data.buffer, this.image.width, this.image.height); }
  get outerHTML() {
    let attrs = '';
    for (const [k, v] of this.attrs) attrs += ` ${k}="${escapeXML(v)}"`;
    // 表示側の書体が違っても枠に収まるよう、計測した幅を持たせる。
    if (this.nodeName === 'text' && !this.attrs.has('textLength') && this.textContent.trim().length > 1) {
      attrs += ` textLength="${+this.measure().width.toFixed(4)}" lengthAdjust="spacingAndGlyphs"`;
    }
    if (this.childNodes.length === 0) return `<${this.nodeName}${attrs}/>`;
    return `<${this.nodeName}${attrs}>${this.childNodes.map((c) => c.outerHTML).join('')}</${this.nodeName}>`;
  }
}
globalThis.document = {
  body: new Element('body'),
  head: new Element('head'),
  createElement: (n) => new Element(n),
  createElementNS: (_ns, n) => new Element(n),
  createTextNode: (s) => new Text(s),
  createProcessingInstruction: (t, d) => new ProcessingInstruction(t, d),
  getElementById: () => null,
  importNode: (n) => n,
};
globalThis.XMLSerializer = class { serializeToString(n) { return n.outerHTML; } };

// Viz.js の代わりに Go 側の Graphviz を使う。インスタンスを先に置くと、エンジンは Promise を待たない。
globalThis.__plantumlVizInstance = {
  renderString(dot, { format, engine }) {
    if (format !== 'svg' || engine !== 'dot') throw new Error(`unsupported Graphviz call: ${engine}, ${format}`);
    return __graphviz(dot);
  },
};
globalThis.PLANTUML_VIZ = { instance: () => Promise.resolve(__plantumlVizInstance) };

// themes.js などは、使う図が来たときに Go 側から読む。
globalThis.PLANTUML_STDLIB_LOADER = (name, ok, fail) => {
  if (__load(name)) ok(); else fail(`${name} is not bundled`);
};

// include されたファイルは Go 側から読む。false を返すと、この関数がないときと同じ失敗になる。
globalThis.PLANTUML_FILE_LOADER = (path, from, ok) => {
  const file = __file(path, from ?? ''); // 読めなければ例外になり、エンジンが失敗として扱う
  if (!file) return false;
  ok(...file);
};

// host.c から呼ばれる。結果は [0: SVG, 1: 図のエラー, 2: エンジンの停止] と文字列の組。
let result;
globalThis.__start = (source) => {
  result = undefined;
  timers.clear();
  __renderToString(source.split(/\r\n|\r|\n/), (svg) => { result = [0, svg]; },
    (message) => { result = [1, message]; }, { maxSvgSize: 65536 });
};
globalThis.__poll = () => {
  if (result) return result;
  if (timers.size === 0) return [2, 'plantuml.js finished without a result'];
  const [id, timer] = [...timers].reduce((a, b) => (b[1].at < a[1].at ? b : a));
  timers.delete(id);
  now = timer.at;
  timer.run();
};
