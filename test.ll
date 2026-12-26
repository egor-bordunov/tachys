@.s20 = private constant [15 x i8] c"Countdown: %d\0A\00"
@.s38 = private constant [5 x i8] c"true\00"
@.s39 = private constant [6 x i8] c"false\00"
@.s41 = private constant [23 x i8] c"Summe: %d, fertig: %s\0A\00"
@.s47 = private constant [8 x i8] c"Fehler\0A\00"

declare i32 @printf(ptr, ...)

define i32 @main() {
entry:
  %v1 = alloca i32
  %v2 = alloca i32
  %v13 = alloca i32
  %v23 = alloca i1
  %v31 = alloca i1
  store i32 0, ptr %v1
  store i32 1, ptr %v2
  br label %head3
head3:
  %r6 = load i32, ptr %v2
  %r7 = icmp sle i32 %r6, 100
  br i1 %r7, label %body4, label %done5
body4:
  %r8 = load i32, ptr %v2
  %r9 = load i32, ptr %v1
  %r10 = add i32 %r9, %r8
  store i32 %r10, ptr %v1
  %r11 = load i32, ptr %v2
  %r12 = add i32 %r11, 1
  store i32 %r12, ptr %v2
  br label %head3
done5:
  store i32 3, ptr %v13
  br label %head14
head14:
  %r17 = load i32, ptr %v13
  %r18 = icmp sgt i32 %r17, 0
  br i1 %r18, label %body15, label %done16
body15:
  %r19 = load i32, ptr %v13
  call i32 (ptr, ...) @printf(ptr @.s20, i32 %r19)
  %r21 = load i32, ptr %v13
  %r22 = sub i32 %r21, 1
  store i32 %r22, ptr %v13
  br label %head14
done16:
  %r26 = load i32, ptr %v1
  %r27 = icmp eq i32 %r26, 5050
  store i1 %r27, ptr %v23
  br i1 %r27, label %right24, label %done25
right24:
  %r28 = load i32, ptr %v13
  %r29 = icmp eq i32 %r28, 0
  store i1 %r29, ptr %v23
  br label %done25
done25:
  %r30 = load i1, ptr %v23
  store i1 %r30, ptr %v31
  %r35 = load i1, ptr %v31
  br i1 %r35, label %then32, label %else33
then32:
  %r36 = load i32, ptr %v1
  %r37 = load i1, ptr %v31
  %r40 = select i1 %r37, ptr @.s38, ptr @.s39
  call i32 (ptr, ...) @printf(ptr @.s41, i32 %r36, ptr %r40)
  br label %done34
else33:
  %r45 = load i1, ptr %v31
  %r46 = xor i1 %r45, true
  br i1 %r46, label %then42, label %else43
then42:
  call i32 (ptr, ...) @printf(ptr @.s47)
  br label %done44
else43:
  br label %done44
done44:
  br label %done34
done34:
  ret i32 0
}
