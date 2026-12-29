// plantuml.js のうち、java.lang.String のメソッドを 1 文字ずつ処理している関数を、
// 同じ結果を返す組み込みメソッドに置き換える。QuickJS には JIT がなく、この差が大きい。
// 標準入力から読み、標準出力に書く。
//
// 短縮名は版ごとに変わるため、名前ではなく構造で探す。from は plantuml.js 1.2026.10 の
// 関数そのもので、$ で始まる名前は任意の識別子に一致する（同じ名前は同じ識別子）。
import { readFileSync, writeFileSync } from 'node:fs';

const rules = [
  { // indexOf(String, int)
    from: `=($a,$b,$c)=>{let $d,$e,$f;$d=$max(0,$c);$e=$a.$s.length-$b.$s.length|0;$l:while(true){if($d>$e)return (-1);$f=0;while(true){if($f>=$b.$s.length)break $l;if($a.$s.charCodeAt(($d+$f|0))!=$b.$s.charCodeAt($f))break;$f=$f+1|0;}$d=$d+1|0;}return $d;}`,
    to: `=($a,$b,$c)=>{if($c<0)$c=0;return $c>$a.$s.length-$b.$s.length?-1:$a.$s.indexOf($b.$s,$c);}`,
  },
  { // lastIndexOf(String, int)
    from: `=($a,$b,$c)=>{let $d,$e;$d=$min($c,$a.$s.length-$b.$s.length|0);$l:while(true){if($d<0)return (-1);$e=0;while(true){if($e>=$b.$s.length)break $l;if($a.$s.charCodeAt(($d+$e|0))!=$b.$s.charCodeAt($e))break;$e=$e+1|0;}$d=$d+(-1)|0;}return $d;}`,
    to: `=($a,$b,$c)=>{return $c<0||$b.$s.length>$a.$s.length?-1:$a.$s.lastIndexOf($b.$s,$c);}`,
  },
  { // indexOf(int, int)
    from: `=($a,$b,$c)=>{let $d,$e,$f,$g;$d=$max(0,$c);if($b>=65536){$e=$hi($b);$f=$lo($b);while(true){if($d>=($a.$s.length-1|0))return (-1);if($a.$s.charCodeAt($d)==$e&&$a.$s.charCodeAt(($d+1|0))==$f)break;$d=$d+1|0;}return $d;}$g=$b&65535;while(true){if($d>=$a.$s.length)return (-1);if($a.$s.charCodeAt($d)==$g)break;$d=$d+1|0;}return $d;}`,
    to: `=($a,$b,$c)=>{return $a.$s.indexOf($b>=65536?String.fromCodePoint($b):String.fromCharCode($b),$c);}`,
  },
  { // startsWith(String, int)
    from: `=($a,$b,$c)=>{let $d,$e,$f;if(($c+$b.$s.length|0)<=$a.$s.length){$d=0;while($d<$b.$s.length){$e=$b.$s.charCodeAt($d);$f=$c+1|0;if($e!=$a.$s.charCodeAt($c))return 0;$d=$d+1|0;$c=$f;}return 1;}return 0;}`,
    to: `=($a,$b,$c)=>{return $c<0?($b.$s.length?0:1):$c>$a.$s.length?0:$a.$s.startsWith($b.$s,$c)?1:0;}`,
  },
  { // endsWith(String)
    from: `=($a,$b)=>{let $c,$d,$e,$f;if($a!==$b){if($b.$s.length<=$a.$s.length){$c=0;$d=$a.$s.length-$b.$s.length|0;while($d<$a.$s.length){$e=$a.$s.charCodeAt($d);$f=$c+1|0;if($e!=$b.$s.charCodeAt($c))return 0;$d=$d+1|0;$c=$f;}return 1;}return 0;}return 1;}`,
    to: `=($a,$b)=>{return $a.$s.endsWith($b.$s)?1:0;}`,
  },
];

const LITERAL = /^(let|while|true|if|return|break|length|charCodeAt|data|\d+)$/;
const escape = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

function compile(from) {
  const seen = new Set();
  const parts = from.match(/\$?\w+|[^\w\s]/g).map((token) => {
    if (!token.startsWith('$') || token === '$') {
      if (/^\w/.test(token) && !LITERAL.test(token)) throw new Error(`unknown word in a pattern: ${token}`);
      return escape(token);
    }
    const name = token.slice(1);
    if (seen.has(name)) return `\\k<${name}>(?![\\w$])`;
    seen.add(name);
    return `(?<${name}>[\\w$]+)`;
  });
  return new RegExp(parts.join('\\s*'), 'g'); // 短縮時の改行はどこにでも入りうる
}

let source = readFileSync(0, 'utf8');
for (const { from, to } of rules) {
  let count = 0;
  source = source.replace(compile(from), (...args) => {
    count++;
    const names = args.at(-1);
    return to.replace(/\$(\w+)/g, (_, name) => names[name]);
  });
  if (count !== 1) throw new Error(`expected one match, got ${count}: ${from.slice(0, 60)}`);
}
writeFileSync(1, source);
