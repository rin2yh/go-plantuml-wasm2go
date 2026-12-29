const now=()=>Date.now();let t0=now();
function go(n,l){let o=null,t=now();R(l,s=>{o=s},e=>{o="ERR "+e});while(o===null&&__q.length)__q.shift()();print(n,now()-t+"ms",String(o).length,String(o).slice(0,90))}
const S=["@startuml","Alice -> Bob : Hello","Bob --> Alice : ok","@enduml"],C=["@startuml","class A","class B","A <|-- B","@enduml"];
go("seq1",S);go("seq2",S);go("seq3",S);go("class1",C);go("class2",C);
