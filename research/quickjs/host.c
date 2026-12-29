#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "quickjs.h"
static JSValue pr(JSContext*c,JSValueConst t,int n,JSValueConst*a){for(int i=0;i<n;i++){const char*s=JS_ToCString(c,a[i]);printf("%s ",s?s:"?");JS_FreeCString(c,s);}printf("\n");fflush(stdout);return JS_UNDEFINED;}
int main(int ac,char**av){size_t cap=32<<20,n=0,r;char*b=malloc(cap);while((r=fread(b+n,1,cap-n-1,stdin))>0)n+=r;b[n]=0;
JSRuntime*rt=JS_NewRuntime();JS_SetMaxStackSize(rt,0);JSContext*c=JS_NewContext(rt);JSValue g=JS_GetGlobalObject(c);JS_SetPropertyStr(c,g,"print",JS_NewCFunction(c,pr,"print",1));
JSValue v;if(ac>1){v=JS_Eval(c,b,n,"all.js",JS_EVAL_TYPE_GLOBAL|JS_EVAL_FLAG_COMPILE_ONLY);size_t l;uint8_t*o=JS_WriteObject(c,&l,v,JS_WRITE_OBJ_BYTECODE|JS_WRITE_OBJ_STRIP_SOURCE|JS_WRITE_OBJ_STRIP_DEBUG);fwrite(o,1,l,stdout);return o?0:2;}
v=JS_ReadObject(c,(uint8_t*)b,n,JS_READ_OBJ_BYTECODE);if(!JS_IsException(v))v=JS_EvalFunction(c,v);
if(JS_IsException(v)){JSValue e=JS_GetException(c);printf("EXC %s\n",JS_ToCString(c,e));return 1;}return 0;}
