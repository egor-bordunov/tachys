@.s102 = private constant [2 x i8] c"\0A\00"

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

declare void @st_reset(ptr)
declare i32 @st_readrune(ptr)
declare void @st_seek(ptr, i32)
declare ptr @st_trimleftfunc(ptr, ptr)
declare ptr @st_before(ptr, ptr)
declare ptr @st_replace(ptr, ptr, ptr, i32)
declare ptr @st_fields(ptr, ptr)
declare i32 @st_builderlen(ptr)
declare i32 @st_readerlen(ptr)
declare i32 @st_lastindexfunc(ptr, ptr)
declare ptr @st_trimfunc(ptr, ptr)
declare ptr @st_trimrightfunc(ptr, ptr)
declare i32 @st_contains(ptr, ptr)
declare i32 @st_comparen(ptr, ptr, i32)
declare ptr @st_repeat(ptr, i32)
declare i32 @st_containsany(ptr, ptr)
declare void @out_putbyte(i32)
declare ptr @io_open(ptr, ptr)
declare i32 @io_eof(ptr)
declare i32 @io_rename(ptr, ptr)
declare i32 @in_readbyte()
declare i32 @st_containsfunc(ptr, ptr)
declare i32 @st_equalfold(ptr, ptr)
declare i32 @st_index(ptr, ptr)
declare ptr @st_join(ptr, i32, ptr)
declare void @io_seek(ptr, i32)
declare i32 @io_tell(ptr)
declare ptr @st_newreader(ptr)
declare void @io_close(ptr)
declare i32 @io_readbyte(ptr)
declare i32 @in_eof()
declare ptr @st_text(ptr)
declare i32 @st_compare(ptr, ptr)
declare i32 @st_span(ptr, ptr)
declare void @io_writebyte(ptr, i32)
declare i32 @st_cspan(ptr, ptr)
declare i32 @st_lastindexbyte(ptr, i32)
declare ptr @st_trim(ptr, ptr)
declare ptr @st_split(ptr, ptr, ptr)
declare ptr @st_splitn(ptr, ptr, i32, ptr)
declare ptr @st_newbuilder()
declare void @st_writebyte(ptr, i32)
declare i32 @st_indexbyte(ptr, i32)
declare i32 @io_error(ptr)
declare void @st_unreadbyte(ptr)
declare ptr @st_fieldsfunc(ptr, ptr, ptr)
declare ptr @st_map(ptr, ptr)
declare i32 @st_hasprefix(ptr, ptr)
declare i32 @st_indexany(ptr, ptr)
declare ptr @st_trimsuffix(ptr, ptr)
declare ptr @st_splitafter(ptr, ptr, ptr)
declare i32 @io_ok(ptr)
declare i32 @st_lastindex(ptr, ptr)
declare i32 @st_lastindexany(ptr, ptr)
declare float @str_tofloat(ptr)
declare ptr @io_readline(ptr)
declare void @io_rewind(ptr)
declare ptr @st_trimspace(ptr)
declare ptr @st_after(ptr, ptr)
declare ptr @st_sub(ptr, i32, i32)
declare void @st_write(ptr, ptr)
declare i32 @st_containsbyte(ptr, i32)
declare ptr @st_toupper(ptr)
declare ptr @st_trimleft(ptr, ptr)
declare ptr @st_trimright(ptr, ptr)
declare ptr @st_trimprefix(ptr, ptr)
declare ptr @st_replaceall(ptr, ptr, ptr)
declare ptr @st_splitaftern(ptr, ptr, i32, ptr)
declare ptr @in_readline()
declare i32 @in_readint()
declare i32 @st_indexfunc(ptr, ptr)
declare i32 @str_toint(ptr)
declare float @in_readfloat()
declare i32 @st_readbyte(ptr)
declare ptr @st_replacepairs(ptr, ptr, i32)
declare i32 @st_hassuffix(ptr, ptr)
declare ptr @st_tolower(ptr)
declare i32 @io_remove(ptr)
declare i32 @st_count(ptr, ptr)
declare void @io_drop(ptr)
declare void @fmt_write(ptr)
declare void @fmtf_int(ptr, i32)
declare void @fmtf_float(ptr, double)
declare void @fmtf_str(ptr, ptr)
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
  %v50 = alloca i32
  %v57 = alloca i32
  %v74 = alloca i32
  %v83 = alloca float
  %v84 = alloca i32
  store i32 100000, ptr %v50
  %r51 = load i32, ptr %v50
  %r52 = sext i32 %r51 to i64
  %r53 = call ptr @tachys_calloc_atomic(i64 %r52, i64 ptrtoint (ptr getelementptr (float, ptr null, i32 1) to i64))
  %r54 = load i32, ptr %v50
  %r55 = sext i32 %r54 to i64
  %r56 = call ptr @tachys_calloc_atomic(i64 %r55, i64 ptrtoint (ptr getelementptr (float, ptr null, i32 1) to i64))
  store i32 0, ptr %v57
  br label %head58
head58:
  %r61 = load i32, ptr %v57
  %r62 = load i32, ptr %v50
  %r63 = icmp slt i32 %r61, %r62
  br i1 %r63, label %body59, label %done60
body59:
  %r65 = load i32, ptr %v57
  %r66 = sext i32 %r65 to i64
  %r67 = getelementptr inbounds float, ptr %r53, i64 %r66
  %r68 = load i32, ptr %v57
  %r69 = srem i32 %r68, 100
  %r70 = sitofp i32 %r69 to float
  %r71 = fmul contract float %r70, 0x3F847AE140000000
  store float %r71, ptr %r67
  br label %next64
next64:
  %r72 = load i32, ptr %v57
  %r73 = add nsw i32 %r72, 1
  store i32 %r73, ptr %v57
  br label %head58
done60:
  store i32 0, ptr %v74
  br label %head75
head75:
  %r78 = load i32, ptr %v74
  %r79 = icmp slt i32 %r78, 20
  br i1 %r79, label %body76, label %done77
body76:
  call void @tc_work(ptr %r53, i32 %r51, ptr %r56, i32 %r54)
  br label %next80
next80:
  %r81 = load i32, ptr %v74
  %r82 = add nsw i32 %r81, 1
  store i32 %r82, ptr %v74
  br label %head75
done77:
  store float 0x0000000000000000, ptr %v83
  store i32 0, ptr %v84
  br label %head85
head85:
  %r88 = load i32, ptr %v84
  %r89 = load i32, ptr %v50
  %r90 = icmp slt i32 %r88, %r89
  br i1 %r90, label %body86, label %done87
body86:
  %r92 = load i32, ptr %v84
  %r93 = sext i32 %r92 to i64
  %r94 = getelementptr inbounds float, ptr %r56, i64 %r93
  %r95 = load float, ptr %r94
  %r96 = load float, ptr %v83
  %r97 = fadd contract float %r96, %r95
  store float %r97, ptr %v83
  br label %next91
next91:
  %r98 = load i32, ptr %v84
  %r99 = add nsw i32 %r98, 1
  store i32 %r99, ptr %v84
  br label %head85
done87:
  %r100 = load float, ptr %v83
  %r101 = fpext float %r100 to double
  call void @fmt_float(double %r101)
  call void @fmt_str(ptr @.s102)
  call void @fmt_print()
  call void @tachys_free(ptr %r53)
  call void @tachys_free(ptr %r56)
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
  %r37 = load float, ptr %v29
  %r38 = load float, ptr %v29
  %r39 = fmul contract float %r37, %r38
  %r40 = fmul contract float %r39, 0x3FE0000000000000
  %r41 = fadd contract float %r40, 0x3FB99999A0000000
  store float %r41, ptr %v29
  br label %next36
next36:
  %r42 = load i32, ptr %v30
  %r43 = add nsw i32 %r42, 1
  store i32 %r43, ptr %v30
  br label %head31
done33:
  %r44 = load i32, ptr %v19
  %r45 = sext i32 %r44 to i64
  %r46 = getelementptr inbounds float, ptr %r16, i64 %r45
  %r47 = load float, ptr %v29
  store float %r47, ptr %r46
  br label %next.par
next.par:
  %r48 = load i32, ptr %v19
  %r49 = add nsw i32 %r48, 1
  store i32 %r49, ptr %v19
  br label %head20
done22:
  ret void
}

