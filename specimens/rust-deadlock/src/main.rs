// Two threads lock two mutexes in opposite order. Both orders are legal Rust,
// so the compiler cannot reject this program; it deadlocks at runtime.
use std::sync::{Arc, Barrier, Mutex};
use std::thread;
use std::time::Duration;

fn main() {
    let left = Arc::new(Mutex::new(0));
    let right = Arc::new(Mutex::new(0));
    let barrier = Arc::new(Barrier::new(2));
    let mut handles = Vec::new();

    for (first, second) in [(left.clone(), right.clone()), (right.clone(), left.clone())] {
        let barrier = barrier.clone();
        handles.push(thread::spawn(move || {
            barrier.wait();
            let _a = first.lock().unwrap();
            println!("locked first");
            thread::sleep(Duration::from_millis(50));
            let _b = second.lock().unwrap();
            println!("locked second");
        }));
    }

    for handle in handles {
        handle.join().unwrap();
    }
}
