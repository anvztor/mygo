// Copyright (c) 2025-2026 yetone, from Alma
// (https://github.com/yetone/alma), under the MIT License:
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

//go:build linux && !android

#include "textflag.h"

// ucontext_t, as the kernel lays it out
#define uc_stack 16
#define uc_rsp 160
#define SYS_sigaltstack 131
#define SS_DISABLE 2

// void gcSignal(int sig, siginfo_t *info, void *ucontext)
//
// A C signal handler with SA_ONSTACK and every signal blocked: see
// signals.go. The registers it changes are the interrupted code's, which
// come back from the ucontext when it returns.
TEXT ·gcSignal(SB), NOSPLIT|NOFRAME, $0-0
	// The thread was in Go code, or this is a thread other than the main.
	MOVQ	uc_rsp(DX), AX
	CMPQ	AX, ·mainStackLo(SB)
	JCS	here
	CMPQ	AX, ·mainStackHi(SB)
	JCC	here
	// There was no alternate stack: this is the thread's own.
	CMPQ	SP, ·mainStackLo(SB)
	JCS	switch
	CMPQ	SP, ·mainStackHi(SB)
	JCS	here

switch:
	MOVQ	SP, BX
	MOVQ	DI, R12
	MOVQ	SI, R13
	MOVQ	DX, R14
	// Under the red zone of the interrupted code.
	LEAQ	-160(AX), CX
	ANDQ	$~15, CX
	MOVQ	CX, SP
	// The handler waits for the signal to come a second time. With the
	// alternate stack on and this code off it, the kernel would write that
	// one over the first, which is needed to return. The return turns it on
	// again too, from the ucontext.
	MOVQ	$0, 0(SP)
	MOVQ	$SS_DISABLE, 8(SP)
	MOVQ	$0, 16(SP)
	MOVQ	SP, DI
	XORL	SI, SI
	MOVL	$SYS_sigaltstack, AX
	SYSCALL
	MOVQ	R12, DI
	MOVQ	R13, SI
	MOVQ	R14, DX
	MOVQ	·gcHandler(SB), AX
	CALL	AX
	LEAQ	uc_stack(R14), DI
	XORL	SI, SI
	MOVL	$SYS_sigaltstack, AX
	SYSCALL
	MOVQ	BX, SP
	RET

here:
	MOVQ	·gcHandler(SB), AX
	JMP	AX

// func gcSignalThunk() uintptr
TEXT ·gcSignalThunk(SB), NOSPLIT, $0-8
	LEAQ	·gcSignal(SB), AX
	MOVQ	AX, ret+0(FP)
	RET
