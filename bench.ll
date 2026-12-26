@.s78 = private constant [4 x i8] c"%g\0A\00"

declare i32 @printf(ptr, ...)
declare ptr @calloc(i64, i64)
declare void @free(ptr)
declare void @tachys_par(i32, i32, ptr, ptr)

define void @tc_saxpy(float %a1, ptr noalias %a3, i32 %len4, ptr noalias %a5, i32 %len6) {
entry:
  %v2 = alloca float
  %v7 = alloca i32
  store float %a1, ptr %v2
  store i32 0, ptr %v7
  br label %head8
head8:
  %r11 = load i32, ptr %v7
  %r12 = icmp slt i32 %r11, %len4
  br i1 %r12, label %body9, label %done10
body9:
  %r13 = load i32, ptr %v7
  %r14 = sext i32 %r13 to i64
  %r15 = getelementptr inbounds float, ptr %a5, i64 %r14
  %r16 = load float, ptr %v2
  %r17 = load i32, ptr %v7
  %r18 = sext i32 %r17 to i64
  %r19 = getelementptr inbounds float, ptr %a3, i64 %r18
  %r20 = load float, ptr %r19
  %r21 = fmul contract float %r16, %r20
  %r22 = load i32, ptr %v7
  %r23 = sext i32 %r22 to i64
  %r24 = getelementptr inbounds float, ptr %a5, i64 %r23
  %r25 = load float, ptr %r24
  %r26 = fadd contract float %r21, %r25
  store float %r26, ptr %r15
  %r27 = load i32, ptr %v7
  %r28 = add nsw i32 %r27, 1
  store i32 %r28, ptr %v7
  br label %head8
done10:
  ret void
}

define i32 @main() {
entry:
  %v29 = alloca i32
  %v36 = alloca i32
  %v52 = alloca i32
  %v60 = alloca float
  %v61 = alloca i32
  store i32 100000, ptr %v29
  %r30 = load i32, ptr %v29
  %r31 = sext i32 %r30 to i64
  %r32 = call ptr @calloc(i64 %r31, i64 4)
  %r33 = load i32, ptr %v29
  %r34 = sext i32 %r33 to i64
  %r35 = call ptr @calloc(i64 %r34, i64 4)
  store i32 0, ptr %v36
  br label %head37
head37:
  %r40 = load i32, ptr %v36
  %r41 = load i32, ptr %v29
  %r42 = icmp slt i32 %r40, %r41
  br i1 %r42, label %body38, label %done39
body38:
  %r43 = load i32, ptr %v36
  %r44 = sext i32 %r43 to i64
  %r45 = getelementptr inbounds float, ptr %r32, i64 %r44
  %r46 = load i32, ptr %v36
  %r47 = srem i32 %r46, 100
  %r48 = sitofp i32 %r47 to float
  %r49 = fmul contract float %r48, 0x3F847AE140000000
  store float %r49, ptr %r45
  %r50 = load i32, ptr %v36
  %r51 = add nsw i32 %r50, 1
  store i32 %r51, ptr %v36
  br label %head37
done39:
  store i32 0, ptr %v52
  br label %head53
head53:
  %r56 = load i32, ptr %v52
  %r57 = icmp slt i32 %r56, 20000
  br i1 %r57, label %body54, label %done55
body54:
  call void @tc_saxpy(float 0x3F50624DE0000000, ptr %r32, i32 %r30, ptr %r35, i32 %r33)
  %r58 = load i32, ptr %v52
  %r59 = add nsw i32 %r58, 1
  store i32 %r59, ptr %v52
  br label %head53
done55:
  store float 0x0000000000000000, ptr %v60
  store i32 0, ptr %v61
  br label %head62
head62:
  %r65 = load i32, ptr %v61
  %r66 = load i32, ptr %v29
  %r67 = icmp slt i32 %r65, %r66
  br i1 %r67, label %body63, label %done64
body63:
  %r68 = load i32, ptr %v61
  %r69 = sext i32 %r68 to i64
  %r70 = getelementptr inbounds float, ptr %r35, i64 %r69
  %r71 = load float, ptr %r70
  %r72 = load float, ptr %v60
  %r73 = fadd contract float %r72, %r71
  store float %r73, ptr %v60
  %r74 = load i32, ptr %v61
  %r75 = add nsw i32 %r74, 1
  store i32 %r75, ptr %v61
  br label %head62
done64:
  %r76 = load float, ptr %v60
  %r77 = fpext float %r76 to double
  call i32 (ptr, ...) @printf(ptr @.s78, double %r77)
  call void @free(ptr %r32)
  call void @free(ptr %r35)
  ret i32 0
}

