@.s82 = private constant [2 x i8] c"\0A\00"

declare void @fmt_long(i64)
declare void @fmtf_long(ptr, i64)
declare void @fmt_char(i32)
declare ptr @str_from(ptr, i32)
declare void @map_delete(ptr, ptr)
declare ptr @tachys_calloc_atomic(i64, i64)
declare ptr @memmove(ptr, ptr, i64)
declare ptr @tachys_append(ptr, ptr, ptr, i64)
declare void @tachys_free_slot(ptr)
declare ptr @tachys_realloc(ptr, i64)
declare void @tachys_bounds(i64, i64, i32, ptr) noreturn cold
declare void @tachys_lock()
declare ptr @memcpy(ptr, ptr, i64)
declare void @tachys_unlock()
declare void @fmt_int(i32)
declare void @fmt_float(double)
declare void @fmt_bool(i32)
declare void @fmt_str(ptr)
declare void @fmt_print()
declare ptr @fmt_take()
declare ptr @str_concat(ptr, ptr)
declare i32 @strcmp(ptr, ptr)
declare i64 @strlen(ptr)
declare ptr @map_new()
declare void @map_free(ptr)
declare i32 @map_len(ptr)
declare i32 @map_has(ptr, ptr)
declare i32 @map_get(ptr, ptr)
declare void @map_set(ptr, ptr, i32)
declare ptr @tachys_calloc(i64, i64)
declare void @tachys_free(ptr)
declare void @tachys_par(i32, i32, ptr, ptr)

declare ptr @st_newreader(ptr)
declare ptr @st_replace(ptr, ptr, ptr, i32)
declare i32 @str_toint(ptr)
declare float @str_tofloat(ptr)
declare ptr @in_readline()
declare i32 @st_index(ptr, ptr)
declare i32 @st_count(ptr, ptr)
declare i32 @st_comparen(ptr, ptr, i32)
declare ptr @st_trim(ptr, ptr)
declare ptr @st_trimprefix(ptr, ptr)
declare ptr @st_replaceall(ptr, ptr, ptr)
declare void @io_rewind(ptr)
declare void @st_reset(ptr)
declare i32 @st_readerlen(ptr)
declare i32 @st_compare(ptr, ptr)
declare i32 @st_span(ptr, ptr)
declare ptr @st_split(ptr, ptr, ptr)
declare i32 @st_readrune(ptr)
declare i32 @st_hasprefix(ptr, ptr)
declare i32 @st_indexbyte(ptr, i32)
declare void @io_close(ptr)
declare i32 @in_readint()
declare void @st_unreadbyte(ptr)
declare i32 @st_containsfunc(ptr, ptr)
declare i32 @st_lastindexbyte(ptr, i32)
declare ptr @st_join(ptr, i32, ptr)
declare i32 @in_readbyte()
declare i32 @st_containsbyte(ptr, i32)
declare ptr @st_sub(ptr, i32, i32)
declare i32 @io_ok(ptr)
declare i32 @io_error(ptr)
declare ptr @st_trimfunc(ptr, ptr)
declare ptr @st_trimright(ptr, ptr)
declare ptr @st_trimsuffix(ptr, ptr)
declare ptr @st_splitn(ptr, ptr, i32, ptr)
declare void @out_putbyte(i32)
declare i32 @in_eof()
declare ptr @st_newbuilder()
declare void @st_seek(ptr, i32)
declare ptr @st_replacepairs(ptr, ptr, i32)
declare ptr @st_map(ptr, ptr)
declare i32 @st_containsany(ptr, ptr)
declare i32 @st_hassuffix(ptr, ptr)
declare i32 @st_lastindexany(ptr, ptr)
declare void @st_write(ptr, ptr)
declare i32 @st_cspan(ptr, ptr)
declare ptr @st_trimspace(ptr)
declare ptr @st_after(ptr, ptr)
declare ptr @st_fields(ptr, ptr)
declare i32 @io_eof(ptr)
declare void @io_writebyte(ptr, i32)
declare i32 @io_tell(ptr)
declare float @in_readfloat()
declare i32 @st_readbyte(ptr)
declare i32 @st_lastindexfunc(ptr, ptr)
declare ptr @st_trimrightfunc(ptr, ptr)
declare i32 @st_equalfold(ptr, ptr)
declare i32 @st_indexany(ptr, ptr)
declare ptr @st_repeat(ptr, i32)
declare ptr @st_tolower(ptr)
declare ptr @st_before(ptr, ptr)
declare ptr @st_splitafter(ptr, ptr, ptr)
declare ptr @st_splitaftern(ptr, ptr, i32, ptr)
declare ptr @io_readline(ptr)
declare i32 @io_readbyte(ptr)
declare i32 @io_remove(ptr)
declare void @st_writebyte(ptr, i32)
declare ptr @st_trimleftfunc(ptr, ptr)
declare ptr @st_trimleft(ptr, ptr)
declare ptr @st_fieldsfunc(ptr, ptr, ptr)
declare i32 @st_contains(ptr, ptr)
declare i32 @st_lastindex(ptr, ptr)
declare ptr @io_open(ptr, ptr)
declare void @io_seek(ptr, i32)
declare ptr @st_text(ptr)
declare i32 @st_builderlen(ptr)
declare i32 @st_indexfunc(ptr, ptr)
declare ptr @st_toupper(ptr)
declare i32 @io_rename(ptr, ptr)
declare void @io_drop(ptr)
declare void @fmt_write(ptr)
declare void @fmtf_int(ptr, i32)
declare void @fmtf_float(ptr, double)
declare void @fmtf_str(ptr, ptr)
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
  %r14 = load i32, ptr %v7
  %r15 = sext i32 %r14 to i64
  %r16 = getelementptr inbounds float, ptr %a5, i64 %r15
  %r17 = load float, ptr %v2
  %r18 = load i32, ptr %v7
  %r19 = sext i32 %r18 to i64
  %r20 = getelementptr inbounds float, ptr %a3, i64 %r19
  %r21 = load float, ptr %r20
  %r22 = fmul contract float %r17, %r21
  %r23 = load i32, ptr %v7
  %r24 = sext i32 %r23 to i64
  %r25 = getelementptr inbounds float, ptr %a5, i64 %r24
  %r26 = load float, ptr %r25
  %r27 = fadd contract float %r22, %r26
  store float %r27, ptr %r16
  br label %next13
next13:
  %r28 = load i32, ptr %v7
  %r29 = add nsw i32 %r28, 1
  store i32 %r29, ptr %v7
  br label %head8
done10:
  ret void
}

define i32 @main() {
entry:
  %v30 = alloca i32
  %v37 = alloca i32
  %v54 = alloca i32
  %v63 = alloca float
  %v64 = alloca i32
  store i32 100000, ptr %v30
  %r31 = load i32, ptr %v30
  %r32 = sext i32 %r31 to i64
  %r33 = call ptr @tachys_calloc_atomic(i64 %r32, i64 ptrtoint (ptr getelementptr (float, ptr null, i32 1) to i64))
  %r34 = load i32, ptr %v30
  %r35 = sext i32 %r34 to i64
  %r36 = call ptr @tachys_calloc_atomic(i64 %r35, i64 ptrtoint (ptr getelementptr (float, ptr null, i32 1) to i64))
  store i32 0, ptr %v37
  br label %head38
head38:
  %r41 = load i32, ptr %v37
  %r42 = load i32, ptr %v30
  %r43 = icmp slt i32 %r41, %r42
  br i1 %r43, label %body39, label %done40
body39:
  %r45 = load i32, ptr %v37
  %r46 = sext i32 %r45 to i64
  %r47 = getelementptr inbounds float, ptr %r33, i64 %r46
  %r48 = load i32, ptr %v37
  %r49 = srem i32 %r48, 100
  %r50 = sitofp i32 %r49 to float
  %r51 = fmul contract float %r50, 0x3F847AE140000000
  store float %r51, ptr %r47
  br label %next44
next44:
  %r52 = load i32, ptr %v37
  %r53 = add nsw i32 %r52, 1
  store i32 %r53, ptr %v37
  br label %head38
done40:
  store i32 0, ptr %v54
  br label %head55
head55:
  %r58 = load i32, ptr %v54
  %r59 = icmp slt i32 %r58, 20000
  br i1 %r59, label %body56, label %done57
body56:
  call void @tc_saxpy(float 0x3F50624DE0000000, ptr %r33, i32 %r31, ptr %r36, i32 %r34)
  br label %next60
next60:
  %r61 = load i32, ptr %v54
  %r62 = add nsw i32 %r61, 1
  store i32 %r62, ptr %v54
  br label %head55
done57:
  store float 0x0000000000000000, ptr %v63
  store i32 0, ptr %v64
  br label %head65
head65:
  %r68 = load i32, ptr %v64
  %r69 = load i32, ptr %v30
  %r70 = icmp slt i32 %r68, %r69
  br i1 %r70, label %body66, label %done67
body66:
  %r72 = load i32, ptr %v64
  %r73 = sext i32 %r72 to i64
  %r74 = getelementptr inbounds float, ptr %r36, i64 %r73
  %r75 = load float, ptr %r74
  %r76 = load float, ptr %v63
  %r77 = fadd contract float %r76, %r75
  store float %r77, ptr %v63
  br label %next71
next71:
  %r78 = load i32, ptr %v64
  %r79 = add nsw i32 %r78, 1
  store i32 %r79, ptr %v64
  br label %head65
done67:
  %r80 = load float, ptr %v63
  %r81 = fpext float %r80 to double
  call void @fmt_float(double %r81)
  call void @fmt_str(ptr @.s82)
  call void @fmt_print()
  call void @tachys_free(ptr %r33)
  call void @tachys_free(ptr %r36)
  ret i32 0
}

