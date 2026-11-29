// The libSystem getattrlist(2) trampoline that getattrlist_darwin.go calls through
// syscall.syscall6, the way golang.org/x/sys/unix reaches libSystem. x/sys/unix exports no
// getattrlist wrapper, and raw syscall numbers are not a stable ABI on macOS.

#include "textflag.h"

TEXT libc_getattrlist_trampoline<>(SB),NOSPLIT,$0-0
	JMP	libc_getattrlist(SB)
GLOBL	·libc_getattrlist_trampoline_addr(SB), RODATA, $8
DATA	·libc_getattrlist_trampoline_addr(SB)/8, $libc_getattrlist_trampoline<>(SB)
