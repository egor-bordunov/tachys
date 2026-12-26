@.s1 = private constant [7 x i8] c"Tachys\00"
@.s6 = private constant [27 x i8] c"Hallo von %s, Version %d!\0A\00"

declare i32 @printf(ptr, ...)

define i32 @main() {
entry:
  %v2 = alloca ptr
  %v3 = alloca i32
  store ptr @.s1, ptr %v2
  store i32 1, ptr %v3
  %r4 = load ptr, ptr %v2
  %r5 = load i32, ptr %v3
  call i32 (ptr, ...) @printf(ptr @.s6, ptr %r4, i32 %r5)
  ret i32 0
}
