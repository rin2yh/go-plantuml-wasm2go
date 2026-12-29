// plantuml.js の構文木を書き換え、関数の呼び出しと実行する命令を減らす。QuickJS には JIT がなく、
// 小さな関数の呼び出しや let の初期化の検査が、そのまま時間になる。
//
// 次の順に書き換える。TeaVM が出力する形だけを対象にし、外れるものはそのまま残す。
//   initializers: 済んだクラスの初期化を呼ばない
//   calls:        小さな関数とコンストラクターを、呼び出し元に展開する
//   methods:      仮想メソッドの中継関数に中身を取り込み、関数直下の let を var にする
import { parse } from './work/acorn/dist/acorn.mjs';

const MAX_EXPRESSION = 160; // 展開する式の長さ
const MAX_METHOD = 400; // 中継関数に取り込むメソッドと、展開するコンストラクターの長さ
const ROUNDS = 3; // 展開した中に現れる呼び出しも、この回数まで展開する

const isFunction = (n) => /Function/.test(n.type);

// 子の節点を、ソースに現れる順に返す。プロパティ名など、変数の参照でない識別子は除く。
function* children(n) {
  for (const key in n) {
    if ((key === 'property' || key === 'key') && !n.computed) continue;
    if (key === 'label') continue;
    const v = n[key];
    if (Array.isArray(v)) { for (const c of v) if (c) yield c; } else if (v && typeof v.type === 'string') yield v;
  }
}
function visit(n, f) {
  if (f(n) === false) return;
  for (const c of children(n)) visit(c, f);
}
function some(n, f) {
  if (f(n)) return true;
  for (const c of children(n)) if (some(c, f)) return true;
  return false;
}

export function inlineCalls(source) {
  source = rewrite(source, 'initializers');
  for (let i = 0; i < ROUNDS; i++) source = rewrite(source, 'calls');
  return rewrite(source, 'methods');
}

function rewrite(source, step) {
  const ast = parse(source, { ecmaVersion: 'latest', sourceType: 'module' });
  const text = (n) => source.slice(n.start, n.end);
  const edits = new Map(); // 開始位置 → { end, make }

  // start から end までを、範囲内の置き換えを済ませて返す。
  const starts = [];
  function render(start, end) {
    let out = '', at = start;
    let i = lowerBound(starts, start);
    for (; i < starts.length && starts[i] < end; i++) {
      if (starts[i] < at) continue;
      const e = edits.get(starts[i]);
      if (e.end > end) continue;
      out += source.slice(at, starts[i]) + e.make();
      at = e.end;
    }
    return out + source.slice(at, end);
  }

  // 一番外側の関数と、どこかで代入される名前を集める。
  const functions = new Map(), assigned = new Set();
  const define = (name, node) => functions.set(name, functions.has(name) ? null : node);
  for (const s of ast.body) {
    if (s.type === 'FunctionDeclaration') define(s.id.name, s);
    if (s.type === 'VariableDeclaration') for (const d of s.declarations) if (d.init) define(d.id.name, d.init);
  }
  visit(ast, (n) => {
    if (n.type === 'AssignmentExpression' && n.left.type === 'Identifier') assigned.add(n.left.name);
    if (n.type === 'UpdateExpression' && n.argument.type === 'Identifier') assigned.add(n.argument.name);
  });
  const lookup = (name) => {
    const f = functions.get(name);
    return f && !assigned.has(name) && isFunction(f) && f.params.every((p) => p.type === 'Identifier') ? f : null;
  };

  const localsCache = new Map();
  function localsOf(f) {
    let names = localsCache.get(f);
    if (!names) {
      names = new Set(f.params.map((p) => p.name));
      visit(f.body, (n) => { if (n.type === 'VariableDeclarator' && n.id.name) names.add(n.id.name); });
      localsCache.set(f, names);
    }
    return names;
  }

  // 展開できる関数なら、中身の式を返す。式の中の引数は \0 で囲む。
  const ALLOWED = /^(Identifier|Literal|MemberExpression|BinaryExpression|LogicalExpression|ConditionalExpression|UnaryExpression|CallExpression|NewExpression|AssignmentExpression|SequenceExpression)$/;
  const PURE = /^(Identifier|Literal|MemberExpression|BinaryExpression|LogicalExpression|ConditionalExpression|UnaryExpression)$/;
  const cache = new Map();
  function template(name) {
    if (cache.has(name)) return cache.get(name);
    cache.set(name, null); // 自分自身を呼ぶ関数は展開しない
    const f = lookup(name);
    const t = f && f.type === 'ArrowFunctionExpression' ? build(name, f) : null;
    cache.set(name, t);
    return t;
  }
  function build(name, f) {
    const params = f.params.map((p) => p.name);
    let nodes, make, isVoid = false;
    if (f.body.type !== 'BlockStatement') {
      nodes = [f.body];
      make = ([x]) => `(${x})`;
    } else {
      const body = f.body.body.filter((s) => !(s.type === 'VariableDeclaration' && s.declarations.every((d) => !d.init)));
      const first = body[0];
      const guarded = first?.type === 'IfStatement' && !first.alternate && first.consequent.type === 'ReturnStatement' && body.length > 1;
      if (guarded) {
        // 先頭が if(条件)return 値; なら、条件が成り立つ間だけ呼び出しを省く。
        const value = first.consequent.argument;
        nodes = value ? [first.test, value] : [first.test];
        if (nodes.some((n) => some(n, (c) => !PURE.test(c.type)))) return null;
        const call = `${name}(${params.map((p) => `\0${p}\0`).join(',')})`;
        make = ([test, x]) => (value ? `(${test}?${x}:${call})` : `(${test}||${call})`);
        isVoid = !value;
        nodes.twice = true;
      } else {
        const end = body.at(-1);
        isVoid = end?.type !== 'ReturnStatement';
        if (body.length === 0 || (!isVoid && !end.argument)) return null;
        if (!body.every((s) => s.type === 'ExpressionStatement' || (s === end && !isVoid))) return null;
        nodes = body.map((s) => s.expression ?? s.argument);
        make = (xs) => `(${xs.join(',')})`;
      }
    }
    if (nodes.reduce((sum, n) => sum + n.end - n.start, 0) > MAX_EXPRESSION) return null;
    const refs = [], free = new Set();
    let ok = true;
    for (const n of nodes) {
      visit(n, (c) => {
        if (!ALLOWED.test(c.type)) ok = false;
        if (c.type === 'AssignmentExpression' && c.left.type === 'Identifier') ok = false;
        if (c.type === 'CallExpression' && c.callee.name === name) ok = false;
        if (c.type === 'Identifier') { if (params.includes(c.name)) refs.push(c); else free.add(c.name); }
      });
    }
    const locals = localsOf(f);
    if (!ok || [...free].some((n) => locals.has(n) || n === 'arguments')) return null;
    const parts = nodes.map((n) => {
      let out = '', at = n.start;
      for (const r of refs.filter((r) => r.start >= n.start && r.end <= n.end).sort((a, b) => a.start - b.start)) {
        out += `${source.slice(at, r.start)}\0${r.name}\0`;
        at = r.end;
      }
      return out + source.slice(at, n.end);
    });
    // 最初に評価されるのが引数で、しかも 1 度しか使わないなら、その引数はどんな式でもよい。
    let head = nodes[0];
    for (;;) {
      const next = head.type === 'MemberExpression' ? head.object
        : /^(Binary|Logical)Expression$/.test(head.type) ? head.left
          : head.type === 'ConditionalExpression' ? head.test
            : head.type === 'UnaryExpression' ? head.argument : null;
      if (!next) break;
      head = next;
    }
    const lead = head.type === 'Identifier' && params.includes(head.name) && !nodes.twice
      && refs.filter((r) => r.name === head.name).length === 1 ? head.name : null;
    return { params, text: make(parts), isVoid, free, lead };
  }

  // 値が途中で変わらない引数: 呼び出し元のローカル変数と定数。
  function simple(arg, locals) {
    if (arg.type === 'Identifier') return locals.has(arg.name) ? arg.name : null;
    if (arg.type === 'Literal' && !arg.regex) return /^\d/.test(arg.raw) ? `(${arg.raw})` : arg.raw;
    if (arg.type === 'UnaryExpression' && arg.operator === '-' && arg.argument.type === 'Literal') return `(${text(arg)})`;
    return null;
  }

  // クラスの初期化関数は、初回の呼び出しで自分自身を空の関数に置き換える。
  // 空の関数の代わりに null を入れ、呼ぶ側で確かめれば、2 回目以降の呼び出しがなくなる。
  const initializers = new Set();
  const stub = step === 'initializers' && [...functions].find(([, f]) => f && f.type === 'ArrowFunctionExpression' && /^\w+=>\w+\.\$clinit=\(\)=>\{\}$/.test(text(f)));
  if (step === 'initializers') {
    if (!stub) throw new Error('class initializer stub not found');
    const [stubName, f] = stub;
    for (const [name, g] of functions) {
      const s = g?.type === 'ArrowFunctionExpression' && g.body.type === 'BlockStatement' && g.body.body[0]?.expression;
      if (s && s.type === 'AssignmentExpression' && s.left.name === name && s.right.type === 'CallExpression' && s.right.callee.name === stubName) initializers.add(name);
    }
    const p = f.params[0].name;
    edits.set(f.start, { end: f.end, make: () => `${p}=>{${p}.$clinit=()=>{};return null;}` });
  }

  // new で作るクラスの、親のコンストラクターの呼び出し。フィールドに定数を入れるだけのものを展開する。
  function fields(name, self, depth = 0) {
    const f = functions.get(name);
    if (!f || assigned.has(name) || f.type !== 'FunctionDeclaration' || f.params.length || depth > 8) return null;
    let alias = null, out = '';
    for (const s of f.body.body) {
      if (s.type === 'VariableDeclaration' && s.declarations.length === 1 && s.declarations[0].init?.type === 'ThisExpression') {
        alias = s.declarations[0].id.name;
        continue;
      }
      const e = s.expression;
      const isSelf = (n) => n.type === 'ThisExpression' || (n.type === 'Identifier' && n.name === alias);
      if (e?.type === 'AssignmentExpression' && e.left.type === 'MemberExpression' && !e.left.computed && isSelf(e.left.object)
        && (e.right.type === 'Literal' || (e.right.type === 'UnaryExpression' && e.right.argument.type === 'Literal'))) {
        out += `${self}.${e.left.property.name}=${text(e.right)};`;
      } else if (e?.type === 'CallExpression' && parentOf(e) && isSelf(e.arguments[0])) {
        const parent = fields(parentOf(e), self, depth + 1);
        if (parent === null) return null;
        out += parent;
      } else return null;
    }
    return out;
  }
  const parentOf = (call) => (call.callee.type === 'MemberExpression' && !call.callee.computed && call.callee.property.name === 'call'
    && call.callee.object.type === 'Identifier' && call.arguments.length === 1 ? call.callee.object.name : null);

  // X=f=>function(p1){return f(this,p1);} の形の中継関数。値は引数の数。
  const relays = new Map();
  for (const [name, f] of functions) {
    const m = f?.type === 'ArrowFunctionExpression' && /^(\w+)=>function\(([\w,]*)\)\{return \1\(this,?([\w,]*)\);\}$/.exec(text(f));
    if (m && m[2] === m[3]) relays.set(name, f.body.params.length);
  }

  // scope は、外側の関数も含めたローカル変数。まとめて展開できるのは、入れ子でない関数の中だけ。
  (function walk(n, scope, flat, parent) {
    if (isFunction(n)) {
      flat = scope.size === 0 && !some(n.body, isFunction);
      scope = new Set([...scope, ...localsOf(n)]);
    }
    if (step === 'methods' && (n === ast || (isFunction(n) && n.body.type === 'BlockStatement'))) {
      // 関数の先頭の段にある let は 1 度しか実行されず、var と同じ意味になる。
      for (const s of n === ast ? n.body : n.body.body) {
        if (s.type === 'VariableDeclaration' && s.kind === 'let') edits.set(s.start, { end: s.start + 3, make: () => 'var' });
      }
    }
    if (n.type === 'ExpressionStatement' && step === 'calls') constructor(n, scope);
    if (n.type === 'CallExpression' && n.callee.type === 'Identifier' && !scope.has(n.callee.name)) {
      const { name } = n.callee;
      if (initializers.has(name)) edits.set(n.start, { end: n.end, make: () => `(${name}&&${name}())` });
      else if (step === 'methods' && relays.has(name)) method(n);
      else if (step !== 'initializers' && flat) call(n, scope, parent);
    }
    for (const c of children(n)) walk(c, scope, flat, n);
  })(ast, new Set(), false, null);

  function constructor(statement, scope) {
    const base = statement.expression.type === 'CallExpression' && parentOf(statement.expression);
    if (!base || scope.has(base)) return;
    const self = statement.expression.arguments[0];
    if (self.type !== 'ThisExpression' && self.type !== 'Identifier') return;
    const body = fields(base, text(self));
    if (body !== null && body.length < MAX_METHOD) edits.set(statement.start, { end: statement.end, make: () => `{${body}}` });
  }

  function method(n) {
    const f = n.arguments.length === 1 && n.arguments[0].type === 'Identifier' ? lookup(n.arguments[0].name) : null;
    if (f?.type !== 'ArrowFunctionExpression' || f.params.length !== relays.get(n.callee.name) + 1 || f.end - f.start > MAX_METHOD) return;
    if (some(f.body, (c) => isFunction(c) || c.type === 'ThisExpression')) return;
    const [self, ...rest] = f.params.map((p) => p.name);
    edits.set(n.start, { end: n.end, make: () => {
      const body = f.body.type === 'BlockStatement' ? render(f.body.start + 1, f.body.end - 1) : `return ${render(f.body.start, f.body.end)};`;
      return `function(${rest}){var ${self}=this;${body}}`;
    } });
  }

  function call(n, locals, parent) {
    const t = template(n.callee.name);
    if (!t || n.arguments.length !== t.params.length || (t.isVoid && parent.type !== 'ExpressionStatement')) return;
    if ([...t.free].some((v) => locals.has(v))) return;
    const values = n.arguments.map((a) => simple(a, locals));
    const others = values.flatMap((v, i) => (v === null ? [i] : []));
    if (others.length > 1) return;
    if (others.length === 1) {
      const [i] = others;
      if (t.params[i] !== t.lead) return;
      if (some(n.arguments[i], (c) => (c.type === 'AssignmentExpression' && c.left.type === 'Identifier') || c.type === 'UpdateExpression')) return;
    }
    edits.set(n.start, { end: n.end, make: () => t.text.replace(/\0([^\0]+)\0/g, (_, p) => {
      const i = t.params.indexOf(p);
      return values[i] ?? `(${render(n.arguments[i].start, n.arguments[i].end)})`;
    }) });
  }

  starts.push(...[...edits.keys()].sort((a, b) => a - b));
  return render(0, source.length);
}

function lowerBound(a, x) {
  let lo = 0, hi = a.length;
  while (lo < hi) { const mid = (lo + hi) >> 1; if (a[mid] < x) lo = mid + 1; else hi = mid; }
  return lo;
}
