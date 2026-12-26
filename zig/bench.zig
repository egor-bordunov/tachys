const std = @import("std");
extern fn printf(format: [*:0]const u8, ...) c_int;

fn saxpy(a: f32, noalias x: []const f32, noalias y: []f32) void {
    const V = @Vector(8, f32);
    const va: V = @splat(a);
    var i: usize = 0;
    while (i + 32 <= x.len) : (i += 32) {
        inline for (0..4) |k| {
            const j = i + k * 8;
            const vx: V = x[j..][0..8].*;
            const vy: V = y[j..][0..8].*;
            y[j..][0..8].* = @mulAdd(V, va, vx, vy);
        }
    }
    while (i < x.len) : (i += 1) y[i] = @mulAdd(f32, a, x[i], y[i]);
}

pub fn main() !void {
    const n = 100000;
    const allocator = std.heap.c_allocator;
    const x = try allocator.alloc(f32, n);
    const y = try allocator.alloc(f32, n);
    for (x, 0..) |*v, i| v.* = @as(f32, @floatFromInt(i % 100)) * 0.01;
    @memset(y, 0);
    var r: usize = 0;
    while (r < 20000) : (r += 1) saxpy(0.001, x, y);
    var sum: f32 = 0;
    for (y) |v| sum += v;
    _ = printf("%g\n", @as(f64, sum));
}
