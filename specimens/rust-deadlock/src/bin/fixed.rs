// Fix: acquire both locks in a deterministic global order.
use std::sync::{Arc, Barrier, Mutex};
use std::thread;
use std::time::Duration;

struct Account {
    id: usize,
    balance: Mutex<i64>,
}

fn transfer(a: &Account, b: &Account, amount: i64) {
    let (first, second) = if a.id < b.id { (a, b) } else { (b, a) };
    let mut first_balance = first.balance.lock().unwrap();
    let mut second_balance = second.balance.lock().unwrap();
    *first_balance -= amount;
    *second_balance += amount;
}

fn main() {
    let a = Arc::new(Account { id: 1, balance: Mutex::new(100) });
    let b = Arc::new(Account { id: 2, balance: Mutex::new(100) });
    let barrier = Arc::new(Barrier::new(2));
    let mut handles = Vec::new();

    for (from, to) in [(a.clone(), b.clone()), (b.clone(), a.clone())] {
        let barrier = barrier.clone();
        handles.push(thread::spawn(move || {
            barrier.wait();
            thread::sleep(Duration::from_millis(10));
            transfer(&from, &to, 10);
        }));
    }

    for handle in handles {
        handle.join().unwrap();
    }
    println!("a={} b={}", *a.balance.lock().unwrap(), *b.balance.lock().unwrap());
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::mpsc;
    use std::time::Duration;

    #[test]
    fn transfer_completes_with_deterministic_lock_order() {
        let a = Arc::new(Account { id: 1, balance: Mutex::new(100) });
        let b = Arc::new(Account { id: 2, balance: Mutex::new(100) });
        let (tx, rx) = mpsc::channel();

        let a2 = a.clone();
        let b2 = b.clone();
        thread::spawn(move || {
            transfer(&a2, &b2, 10);
            tx.send(()).unwrap();
        });

        assert!(rx.recv_timeout(Duration::from_secs(1)).is_ok());
        assert_eq!(*a.balance.lock().unwrap(), 90);
        assert_eq!(*b.balance.lock().unwrap(), 110);
    }
}
