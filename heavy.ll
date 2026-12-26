@.s98 = private constant [4 x i8] c"%g\0A\00"

declare i32 @printf(ptr, ...)
declare ptr @calloc(i64, i64)
declare void @free(ptr)
declare void @tachys_par(i32, i32, ptr, ptr)

define void @tc_work(ptr noalias %a1, i32 %len2, ptr noalias %a3, i32 %len4) {
entry:
  %ctx5 = alloca { ptr, i32, ptr, i32 }
  %r6 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx5, i32 0, i32 0
  store ptr %a1, ptr %r6
  %r7 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx5, i32 0, i32 1
  store i32 %len2, ptr %r7
  %r8 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx5, i32 0, i32 2
  store ptr %a3, ptr %r8
  %r9 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx5, i32 0, i32 3
  store i32 %len4, ptr %r9
  call void @tachys_par(i32 0, i32 %len2, ptr @par10, ptr %ctx5)
  ret void
}

define i32 @main() {
entry:
  %v49 = alloca i32
  %v56 = alloca i32
  %v72 = alloca i32
  %v80 = alloca float
  %v81 = alloca i32
  store i32 100000, ptr %v49
  %r50 = load i32, ptr %v49
  %r51 = sext i32 %r50 to i64
  %r52 = call ptr @calloc(i64 %r51, i64 4)
  %r53 = load i32, ptr %v49
  %r54 = sext i32 %r53 to i64
  %r55 = call ptr @calloc(i64 %r54, i64 4)
  store i32 0, ptr %v56
  br label %head57
head57:
  %r60 = load i32, ptr %v56
  %r61 = load i32, ptr %v49
  %r62 = icmp slt i32 %r60, %r61
  br i1 %r62, label %body58, label %done59
body58:
  %r63 = load i32, ptr %v56
  %r64 = sext i32 %r63 to i64
  %r65 = getelementptr inbounds float, ptr %r52, i64 %r64
  %r66 = load i32, ptr %v56
  %r67 = srem i32 %r66, 100
  %r68 = sitofp i32 %r67 to float
  %r69 = fmul contract float %r68, 0x3F847AE140000000
  store float %r69, ptr %r65
  %r70 = load i32, ptr %v56
  %r71 = add nsw i32 %r70, 1
  store i32 %r71, ptr %v56
  br label %head57
done59:
  store i32 0, ptr %v72
  br label %head73
head73:
  %r76 = load i32, ptr %v72
  %r77 = icmp slt i32 %r76, 20
  br i1 %r77, label %body74, label %done75
body74:
  call void @tc_work(ptr %r52, i32 %r50, ptr %r55, i32 %r53)
  %r78 = load i32, ptr %v72
  %r79 = add nsw i32 %r78, 1
  store i32 %r79, ptr %v72
  br label %head73
done75:
  store float 0x0000000000000000, ptr %v80
  store i32 0, ptr %v81
  br label %head82
head82:
  %r85 = load i32, ptr %v81
  %r86 = load i32, ptr %v49
  %r87 = icmp slt i32 %r85, %r86
  br i1 %r87, label %body83, label %done84
body83:
  %r88 = load i32, ptr %v81
  %r89 = sext i32 %r88 to i64
  %r90 = getelementptr inbounds float, ptr %r55, i64 %r89
  %r91 = load float, ptr %r90
  %r92 = load float, ptr %v80
  %r93 = fadd contract float %r92, %r91
  store float %r93, ptr %v80
  %r94 = load i32, ptr %v81
  %r95 = add nsw i32 %r94, 1
  store i32 %r95, ptr %v81
  br label %head82
done84:
  %r96 = load float, ptr %v80
  %r97 = fpext float %r96 to double
  call i32 (ptr, ...) @printf(ptr @.s98, double %r97)
  call void @free(ptr %r52)
  call void @free(ptr %r55)
  ret i32 0
}

define internal void @par10(i32 %lo, i32 %hi, ptr %ctx) {
entry:
  %v19 = alloca i32
  %v29 = alloca float
  %v30 = alloca i32
  %r11 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx, i32 0, i32 0
  %r12 = load ptr, ptr %r11
  %r13 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx, i32 0, i32 1
  %r14 = load i32, ptr %r13
  %r15 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx, i32 0, i32 2
  %r16 = load ptr, ptr %r15
  %r17 = getelementptr { ptr, i32, ptr, i32 }, ptr %ctx, i32 0, i32 3
  %r18 = load i32, ptr %r17
  store i32 %lo, ptr %v19
  br label %head20
head20:
  %r23 = load i32, ptr %v19
  %r24 = icmp slt i32 %r23, %hi
  br i1 %r24, label %body21, label %done22
body21:
  %r25 = load i32, ptr %v19
  %r26 = sext i32 %r25 to i64
  %r27 = getelementptr inbounds float, ptr %r12, i64 %r26
  %r28 = load float, ptr %r27
  store float %r28, ptr %v29
  store i32 0, ptr %v30
  br label %head31
head31:
  %r34 = load i32, ptr %v30
  %r35 = icmp slt i32 %r34, 200
  br i1 %r35, label %body32, label %done33
body32:
  %r36 = load float, ptr %v29
  %r37 = load float, ptr %v29
  %r38 = fmul contract float %r36, %r37
  %r39 = fmul contract float %r38, 0x3FE0000000000000
  %r40 = fadd contract float %r39, 0x3FB99999A0000000
  store float %r40, ptr %v29
  %r41 = load i32, ptr %v30
  %r42 = add nsw i32 %r41, 1
  store i32 %r42, ptr %v30
  br label %head31
done33:
  %r43 = load i32, ptr %v19
  %r44 = sext i32 %r43 to i64
  %r45 = getelementptr inbounds float, ptr %r16, i64 %r44
  %r46 = load float, ptr %v29
  store float %r46, ptr %r45
  %r47 = load i32, ptr %v19
  %r48 = add nsw i32 %r47, 1
  store i32 %r48, ptr %v19
  br label %head20
done22:
  ret void
}

