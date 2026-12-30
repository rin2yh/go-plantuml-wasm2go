// A WASI program starts in "/", so move to the folder of the diagram, which the Go side passes in PWD.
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
