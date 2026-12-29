// plantuml.js のうち、文字や配列の要素を 1 つずつ処理している関数を、同じ結果を返す
// 組み込みメソッドに置き換え、inline.mjs で関数の呼び出しを減らす。QuickJS には JIT がなく、この差が大きい。
// 標準入力から読み、標準出力に書く。
//
// 短縮名は版ごとに変わるため、名前ではなく構造で探す。from は plantuml.js 1.2026.10 の
// 関数そのもので、$ で始まる名前は任意の識別子に一致する（同じ名前は同じ識別子）。
import { readFileSync, writeFileSync } from 'node:fs';
import { inlineCalls } from './inline.mjs';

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
  { // startsWith(String, int) と、続けて定義される startsWith(String)
    from: `=($a,$b,$c)=>{let $d,$e,$f;if(($c+$b.$s.length|0)<=$a.$s.length){$d=0;while($d<$b.$s.length){$e=$b.$s.charCodeAt($d);$f=$c+1|0;if($e!=$a.$s.charCodeAt($c))return 0;$d=$d+1|0;$c=$f;}return 1;}return 0;},$name=($p,$q)=>{if($p!==$q)return $self($p,$q,0);return 1;}`,
    to: `=($a,$b,$c)=>{return $c<0?($b.$s.length?0:1):$c>$a.$s.length?0:$a.$s.startsWith($b.$s,$c)?1:0;},$name=($p,$q)=>{return $p.$s.startsWith($q.$s)?1:0;}`,
  },
  { // endsWith(String)
    from: `=($a,$b)=>{let $c,$d,$e,$f;if($a!==$b){if($b.$s.length<=$a.$s.length){$c=0;$d=$a.$s.length-$b.$s.length|0;while($d<$a.$s.length){$e=$a.$s.charCodeAt($d);$f=$c+1|0;if($e!=$b.$s.charCodeAt($c))return 0;$d=$d+1|0;$c=$f;}return 1;}return 0;}return 1;}`,
    to: `=($a,$b)=>{return $a.$s.endsWith($b.$s)?1:0;}`,
  },
  { // contains(CharSequence)
    from: `=($a,$b)=>{let $c,$d,$e;$c=$a.$s.length;$b=$b;$d=$c-$b.$s.length|0;$c=0;while($c<=$d){$e=0;while(true){if($e>=$b.$s.length)return 1;if($a.$s.charCodeAt(($c+$e|0))!=$charAt($b,$e))break;$e=$e+1|0;}$c=$c+1|0;}return 0;}`,
    to: `=($a,$b)=>{return $a.$s.includes($b.$s)?1:0;}`,
  },
  { // char[] から String。短いときに 1 文字ずつ連結しているのをやめる
    from: `if($count<=16){for(let $i=$offset;$i<$limit;$i=$i+1|0){$result+=String.fromCharCode($array[$i]);}}else {`,
    to: `if($count>0){`,
  },
  { // StringBuilder: 挿入位置より後ろをずらす
    from: `$f=$e-1|0;while($f>=0){$g=$a.$buf.data;$g[$c+$f|0]=$g[$b+$f|0];$f=$f+(-1)|0;}`,
    to: `if($e>0)$a.$buf.data.copyWithin($c,$b,$b+$e|0);`,
  },
  { // StringBuilder.insert(int, String)
    from: `$d=$a.$len-1|0;while($d>=$b){$a.$buf.data[$d+$c.$s.length|0]=$a.$buf.data[$d];$d=$d+(-1)|0;}$a.$len=$a.$len+$c.$s.length|0;$e=0;while($e<$c.$s.length){$f=$a.$buf.data;$g=$b+1|0;$f[$b]=$charAt($c,$e);$e=$e+1|0;$b=$g;}`,
    to: `$f=$a.$buf.data;$g=$c.$s;if($b<$a.$len)$f.copyWithin($b+$g.length|0,$b,$a.$len);$a.$len=$a.$len+$g.length|0;for($e=0,$d=$g.length;$e<$d;$e++)$f[$b++]=$g.charCodeAt($e);`,
  },
  { // Arrays.fill(配列, int, int, 値)
    from: `while($c<$d){$f=$b.data;$g=$c+1|0;$f[$c]=$e;$c=$g;}`,
    to: `if($c<$d)$b.data.fill($e,Math.max(0,$c),$d);`,
    count: 2,
  },
  { // Arrays.copyOf(基本型の配列, int)
    from: `$d=$create($c);$e=$d.data;$f=$min($c,$b.length);$g=0;while($g<$f){$e[$g]=$b[$g];$g=$g+1|0;}return $d;`,
    to: `$d=$create($c);$d.data.set($c<$b.length?$b.subarray(0,$c):$b);return $d;`,
    count: 3,
  },
  { // Character.getType(int) の二分探索。結果を覚えておく
    from: `$d=$table.data;$e=0;$c=$d.length-1|0;while($e<=$c){$f=($e+$c|0)/2|0;$g=$d[$f];if($b>=$g.$end)$e=$f+1|0;else{$c=$g.$start;if($b>=$c)return $g.$types.data[$b-$c|0];$c=$f-1|0;}}return 0;`,
    to: `$d=$table.data;const known=$d.known??=new Map();$c=known.get($b);if($c!==undefined)return $c;$e=0;$c=$d.length-1|0;while($e<=$c){$f=($e+$c|0)/2|0;$g=$d[$f];if($b>=$g.$end)$e=$f+1|0;else{$c=$g.$start;if($b>=$c){$c=$g.$types.data[$b-$c|0];known.set($b,$c);return $c;}$c=$f-1|0;}}return 0;`,
  },
];

const LITERAL = /^(let|while|true|if|return|break|length|charCodeAt|data|else|for|String|fromCharCode|\d+)$/;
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
for (const { from, to, count: want = 1 } of rules) {
  let count = 0;
  source = source.replace(compile(from), (...args) => {
    count++;
    const names = args.at(-1);
    return to.replace(/\$(\w+)/g, (_, name) => {
      if (!(name in names)) throw new Error(`unknown name in a replacement: ${name}`);
      return names[name];
    });
  });
  if (count !== want) throw new Error(`expected ${want} matches, got ${count}: ${from.slice(0, 60)}`);
}
writeFileSync(1, inlineCalls(source));
