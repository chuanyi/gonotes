//go:build windows

#include "textflag.h"

// LONG handler(EXCEPTION_POINTERS *p), Windows x64 ABI.
TEXT ·threadNameHandler(SB), NOSPLIT|NOFRAME, $0-0
	XORL AX, AX
	TESTQ CX, CX
	JE done
	MOVQ (CX), DX
	TESTQ DX, DX
	JE done
	CMPL (DX), $0x406d1388
	JNE done
	// Only EXCEPTION_NONCONTINUABLE forbids resuming this notification.
	TESTL $1, 4(DX)
	JNE done
	MOVQ $-1, AX
done:
	RET

TEXT ·threadNameHandlerAddress(SB), NOSPLIT, $0-8
	LEAQ ·threadNameHandler(SB), AX
	MOVQ AX, ret+0(FP)
	RET
