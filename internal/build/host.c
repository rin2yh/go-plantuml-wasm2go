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

// Go 側に埋め込んだ themes.js などを渡す。malloc した領域を返す。無ければ NULL。
__attribute__((import_module("host"), import_name("resource"))) char *host_resource(const char *name, size_t len);

// RGBA の画素を PNG の data URL にする。malloc した領域を返す。失敗したら NULL。
__attribute__((import_module("host"), import_name("png"))) char *host_png(const uint8_t *rgba, int width, int height);

// include されたファイルを渡す。from は読み込み元の識別子で、図そのものからなら空。malloc した
// 領域を返し、先頭 1 バイトが 0 なら続きは NUL 終端の識別子と中身、1 ならエラーメッセージ。
// 読み込み元が設定されていなければ NULL。
__attribute__((import_module("host"), import_name("file"))) char *host_file(const char *path, size_t path_len,
                                                                            const char *from, size_t from_len);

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

// 埋め込みのスクリプトを評価し、見つかったかどうかを返す。
static JSValue js_load(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  size_t len;
  const char *name = JS_ToCStringLen(c, &len, argv[0]);
  if (!name) return JS_EXCEPTION;
  char *src = host_resource(name, len);
  if (!src) {
    JS_FreeCString(c, name);
    return JS_FALSE;
  }
  JSValue v = JS_Eval(c, src, strlen(src), name, JS_EVAL_TYPE_GLOBAL);
  JS_FreeCString(c, name);
  free(src);
  if (JS_IsException(v)) return v;
  JS_FreeValue(c, v);
  return JS_TRUE;
}

static JSValue js_png(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  size_t len;
  int32_t width, height;
  uint8_t *rgba = JS_GetArrayBuffer(c, &len, argv[0]);
  if (!rgba || JS_ToInt32(c, &width, argv[1]) || JS_ToInt32(c, &height, argv[2])) return JS_EXCEPTION;
  if (width <= 0 || height <= 0 || (uint64_t)width * height * 4 != len) return JS_ThrowRangeError(c, "bad image size");
  char *url = host_png(rgba, width, height);
  if (!url) return JS_ThrowInternalError(c, "cannot encode a PNG");
  JSValue v = JS_NewString(c, url);
  free(url);
  return v;
}

// [識別子, 中身] を返す。読み込み元が設定されていなければ null。
static JSValue js_file(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  size_t path_len, from_len;
  const char *path = JS_ToCStringLen(c, &path_len, argv[0]);
  if (!path) return JS_EXCEPTION;
  const char *from = JS_ToCStringLen(c, &from_len, argv[1]);
  if (!from) {
    JS_FreeCString(c, path);
    return JS_EXCEPTION;
  }
  char *res = host_file(path, path_len, from, from_len);
  JS_FreeCString(c, path);
  JS_FreeCString(c, from);
  if (!res) return JS_NULL;
  JSValue v;
  if (res[0]) {
    // InternalError は JS の catch で捕まえられず、エンジンが止まる
    v = JS_ThrowPlainError(c, "%s", res + 1);
  } else {
    const char *id = res + 1;
    v = JS_NewArray(c);
    JS_SetPropertyUint32(c, v, 0, JS_NewString(c, id));
    JS_SetPropertyUint32(c, v, 1, JS_NewString(c, id + strlen(id) + 1));
  }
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
  JS_SetPropertyStr(ctx, global, "__png", JS_NewCFunction(ctx, js_png, "__png", 3));
  JS_SetPropertyStr(ctx, global, "__load", JS_NewCFunction(ctx, js_load, "__load", 1));
  JS_SetPropertyStr(ctx, global, "__file", JS_NewCFunction(ctx, js_file, "__file", 2));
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

static JSValue call(const char *name, int argc, JSValueConst *argv) {
  JSValue global = JS_GetGlobalObject(ctx);
  JSValue fn = JS_GetPropertyStr(ctx, global, name);
  JSValue res = JS_Call(ctx, fn, global, argc, argv);
  JS_FreeValue(ctx, fn);
  JS_FreeValue(ctx, global);
  return res;
}

// 0 なら pu_out が SVG、1 ならエラーメッセージ。2 もエラーだが、エンジンは描画の途中で
// 止まっているため、もう使えない。
EXPORT(pu_render) int pu_render(const char *src, size_t len) {
  JSValue arg = JS_NewStringLen(ctx, src, len);
  JSValue res = call("__start", 1, &arg);
  JS_FreeValue(ctx, arg);
  // ブラウザのイベントループと同じく、Promise をすべて進めてからタイマーを 1 つ動かす。
  while (JS_IsUndefined(res)) {
    JSContext *c;
    int more;
    while ((more = JS_ExecutePendingJob(rt, &c)) > 0) {}
    if (more < 0) {
      set_out(JS_GetException(c));
      return 2;
    }
    res = call("__poll", 0, NULL);
  }
  if (JS_IsException(res)) {
    set_out(JS_GetException(ctx));
    return 2;
  }
  int32_t status = 2;
  JSValue first = JS_GetPropertyUint32(ctx, res, 0);
  JS_ToInt32(ctx, &status, first);
  JS_FreeValue(ctx, first);
  set_out(JS_GetPropertyUint32(ctx, res, 1));
  JS_FreeValue(ctx, res);
  return status;
}
#endif
