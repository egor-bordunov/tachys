fn saxpy(a: f32, x: &[f32], y: &mut [f32]) {
    for (y, x) in y.iter_mut().zip(x) {
        *y = a.mul_add(*x, *y);
    }
}

fn main() {
    let n = 100000;
    let x: Vec<f32> = (0..n).map(|i| (i % 100) as f32 * 0.01).collect();
    let mut y = vec![0.0f32; n];
    for _ in 0..20000 {
        saxpy(0.001, &x, &mut y);
    }
    let sum: f32 = y.iter().sum();
    println!("{sum}");
}
