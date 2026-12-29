// QuickJS を組み込み、公式 plantuml.js のバイトコードを実行する。
// 引数なしの wasm（reactor）では pu_* を公開し、COMPILER 定義時はバイトコード生成コマンドになる。
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "quickjs.h"

#ifdef COMPILER
int main(void) {
  size_t cap = 32 << 20, n = 0, r, len;
  char *src = malloc(cap);
  while ((r = fread(src + n, 1, cap - n - 1, stdin)) > 0) n += r;
  src[n] = 0;
  JSContext *ctx = JS_NewContext(JS_NewRuntime());
  JSValue fn = JS_Eval(ctx, src, n, "plantuml.js", JS_EVAL_TYPE_GLOBAL | JS_EVAL_FLAG_COMPILE_ONLY);
  if (JS_IsException(fn)) {
    fprintf(stderr, "%s\n", JS_ToCString(ctx, JS_GetException(ctx)));
    return 1;
  }
  uint8_t *out = JS_WriteObject(ctx, &len, fn,
                                JS_WRITE_OBJ_BYTECODE | JS_WRITE_OBJ_STRIP_SOURCE | JS_WRITE_OBJ_STRIP_DEBUG);
  return out && fwrite(out, 1, len, stdout) == len ? 0 : 1;
}
#else
#define EXPORT(name) __attribute__((export_name(#name)))

// Go 側の Graphviz を呼ぶ。malloc した領域を返し、先頭 1 バイトが 0 なら続きは SVG、
// 1 ならエラーメッセージ。確保に失敗したら NULL。
__attribute__((import_module("host"), import_name("graphviz"))) char *host_graphviz(const char *dot, size_t len);

static JSRuntime *rt;
static JSContext *ctx;
static const char *out;
static size_t out_len;

static void set_out(JSValue v) {
  if (out) JS_FreeCString(ctx, out);
  out = JS_ToCStringLen(ctx, &out_len, v);
  if (!out) out_len = 0;
  JS_FreeValue(ctx, v);
}

static JSValue js_graphviz(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  size_t len;
  const char *dot = JS_ToCStringLen(c, &len, argv[0]);
  if (!dot) return JS_EXCEPTION;
  char *res = host_graphviz(dot, len);
  JS_FreeCString(c, dot);
  if (!res) return JS_ThrowOutOfMemory(c);
  JSValue v = res[0] ? JS_ThrowInternalError(c, "%s", res + 1) : JS_NewString(c, res + 1);
  free(res);
  return v;
}

EXPORT(pu_alloc) void *pu_alloc(size_t n) { return malloc(n); }
EXPORT(pu_free) void pu_free(void *p) { free(p); }
EXPORT(pu_out) const char *pu_out(void) { return out; }
EXPORT(pu_out_len) size_t pu_out_len(void) { return out_len; }

// 0 なら成功。失敗時は pu_out がメッセージになる。
EXPORT(pu_init) int pu_init(const uint8_t *code, size_t len) {
  rt = JS_NewRuntime();
  JS_SetMaxStackSize(rt, 12 << 20);
  ctx = JS_NewContext(rt);
  JSValue global = JS_GetGlobalObject(ctx);
  JS_SetPropertyStr(ctx, global, "__graphviz", JS_NewCFunction(ctx, js_graphviz, "__graphviz", 1));
  JS_FreeValue(ctx, global);
  JSValue v = JS_ReadObject(ctx, code, len, JS_READ_OBJ_BYTECODE);
  if (!JS_IsException(v)) v = JS_EvalFunction(ctx, v);
  if (JS_IsException(v)) {
    set_out(JS_GetException(ctx));
    return 1;
  }
  JS_FreeValue(ctx, v);
  return 0;
}

// 0 なら pu_out が SVG、1 ならエラーメッセージになる。
EXPORT(pu_render) int pu_render(const char *src, size_t len) {
  JSValue global = JS_GetGlobalObject(ctx);
  JSValue fn = JS_GetPropertyStr(ctx, global, "__render");
  JSValue arg = JS_NewStringLen(ctx, src, len);
  JSValue res = JS_Call(ctx, fn, global, 1, &arg);
  JS_FreeValue(ctx, arg);
  JS_FreeValue(ctx, fn);
  JS_FreeValue(ctx, global);
  if (JS_IsException(res)) {
    set_out(JS_GetException(ctx));
    return 1;
  }
  JSValue ok = JS_GetPropertyUint32(ctx, res, 0);
  int failed = !JS_ToBool(ctx, ok);
  JS_FreeValue(ctx, ok);
  set_out(JS_GetPropertyUint32(ctx, res, 1));
  JS_FreeValue(ctx, res);
  return failed;
}
#endif
