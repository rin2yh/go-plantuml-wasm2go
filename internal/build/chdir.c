// WASI のプログラムは "/" で始まるため、Go 側が PWD で渡す図のフォルダーへ移る。
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
__attribute__((constructor)) static void enter_pwd(void) {
  const char *dir = getenv("PWD");
  if (dir && chdir(dir) != 0) {
    perror(dir);
    _exit(1);
  }
}
