globalThis.window=globalThis;globalThis.self=globalThis;
globalThis.__q=[];globalThis.setTimeout=(f,ms,...a)=>{__q.push(()=>f(...a));return __q.length};globalThis.clearTimeout=()=>{};
const esc=s=>String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
class N{constructor(n){this.nodeName=this.tagName=n;this.nodeType=1;this.childNodes=[];this.attrs=new Map();this.style={};this.parentNode=null}
get firstChild(){return this.childNodes[0]||null} get lastChild(){return this.childNodes.at(-1)||null} get children(){return this.childNodes}
appendChild(c){if(c.parentNode)c.parentNode.removeChild(c);c.parentNode=this;this.childNodes.push(c);return c}
insertBefore(c,r){const i=this.childNodes.indexOf(r);c.parentNode=this;i<0?this.childNodes.push(c):this.childNodes.splice(i,0,c);return c}
removeChild(c){this.childNodes=this.childNodes.filter(x=>x!==c);c.parentNode=null;return c}
setAttribute(k,v){this.attrs.set(k,String(v))} setAttributeNS(_,k,v){this.attrs.set(k,String(v))}
getAttribute(k){return this.attrs.get(k)??null} removeAttribute(k){this.attrs.delete(k)} hasAttribute(k){return this.attrs.has(k)}
set textContent(t){this.childNodes=[T(t)]} get textContent(){return this.childNodes.map(c=>c.textContent).join('')}
getContext(){return{font:'',measureText(s){const m=/([\d.]+)px/.exec(this.font);const z=m?+m[1]:13;return{width:[...s].reduce((w,c)=>w+(c.codePointAt(0)>0x2e80?1:.55),0)*z,fontBoundingBoxAscent:z*.93,fontBoundingBoxDescent:z*.24,actualBoundingBoxAscent:z*.75,actualBoundingBoxDescent:z*.2}}}}
get outerHTML(){return ser(this)}}
const T=t=>({nodeType:3,textContent:String(t),nodeValue:String(t)});
const ser=n=>n.nodeType===7?`<?${n.nodeName} ${n.data}?>`:n.nodeType===3?esc(n.textContent):`<${n.nodeName}${[...n.attrs].map(([k,v])=>` ${k}="${esc(v)}"`).join('')}>${n.childNodes.map(ser).join('')}</${n.nodeName}>`;
globalThis.document={createElement:n=>new N(n),createElementNS:(_,n)=>new N(n),createTextNode:T,createComment:t=>T(''),getElementById:()=>null,body:new N('body'),head:new N('head'),importNode:n=>n};
globalThis.XMLSerializer=class{serializeToString(n){return ser(n)}};
globalThis.console??={log(...a){print(...a)},warn(...a){print(...a)},error(...a){print(...a)},info(){}};
N.prototype.getBBox=function(){let z=+(this.getAttribute('font-size')||13);const w=[...this.textContent].reduce((w,c)=>w+(c.codePointAt(0)>0x2e80?1:.55),0)*z;return{x:0,y:-z*.93,width:w,height:z*1.17}};
N.prototype.getComputedTextLength=function(){return this.getBBox().width};
const pi=(t,d)=>({nodeType:7,nodeName:t,data:d,textContent:''});const _s=ser;
document.createProcessingInstruction=pi;
Object.defineProperty(N.prototype,'ownerDocument',{get(){return document}});
