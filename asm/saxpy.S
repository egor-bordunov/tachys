// saxpy von Hand: AVX2 + FMA (Intel/AMD) oder NEON (ARM, z. B. Apple Silicon).
// void saxpy(float a, const float *x, float *y, long n)
#ifdef __APPLE__
#define SAXPY _saxpy
#else
#define SAXPY saxpy
#endif
    .text
    .globl SAXPY
    .p2align 4
SAXPY:
#if defined(__x86_64__)
    // a = xmm0, x = rdi, y = rsi, n = rdx
    vbroadcastss %xmm0, %ymm0
    xorl %eax, %eax
    movq %rdx, %rcx
    andq $-32, %rcx
    jz 2f
1:  vmovups   (%rsi,%rax,4), %ymm1
    vmovups 32(%rsi,%rax,4), %ymm2
    vmovups 64(%rsi,%rax,4), %ymm3
    vmovups 96(%rsi,%rax,4), %ymm4
    vfmadd231ps   (%rdi,%rax,4), %ymm0, %ymm1
    vfmadd231ps 32(%rdi,%rax,4), %ymm0, %ymm2
    vfmadd231ps 64(%rdi,%rax,4), %ymm0, %ymm3
    vfmadd231ps 96(%rdi,%rax,4), %ymm0, %ymm4
    vmovups %ymm1,   (%rsi,%rax,4)
    vmovups %ymm2, 32(%rsi,%rax,4)
    vmovups %ymm3, 64(%rsi,%rax,4)
    vmovups %ymm4, 96(%rsi,%rax,4)
    addq $32, %rax
    cmpq %rcx, %rax
    jb 1b
2:  cmpq %rdx, %rax
    jae 4f
3:  vmovss (%rsi,%rax,4), %xmm1
    vfmadd231ss (%rdi,%rax,4), %xmm0, %xmm1
    vmovss %xmm1, (%rsi,%rax,4)
    incq %rax
    cmpq %rdx, %rax
    jb 3b
4:  vzeroupper
    ret
#elif defined(__aarch64__)
    // a = s0, x = x0, y = x1, n = x2
    cmp x2, #16
    b.lt 2f
1:  ldp q1, q2, [x0], #32
    ldp q3, q4, [x0], #32
    ldp q5, q6, [x1]
    ldp q7, q16, [x1, #32]
    fmla v5.4s, v1.4s, v0.s[0]
    fmla v6.4s, v2.4s, v0.s[0]
    fmla v7.4s, v3.4s, v0.s[0]
    fmla v16.4s, v4.4s, v0.s[0]
    stp q5, q6, [x1], #32
    stp q7, q16, [x1], #32
    sub x2, x2, #16
    cmp x2, #16
    b.ge 1b
2:  cbz x2, 4f
3:  ldr s1, [x0], #4
    ldr s2, [x1]
    fmadd s2, s0, s1, s2
    str s2, [x1], #4
    subs x2, x2, #1
    b.ne 3b
4:  ret
#endif
#ifdef __linux__
    .section .note.GNU-stack,"",@progbits
#endif
