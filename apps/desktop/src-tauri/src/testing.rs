use std::sync::{Mutex, Once, PoisonError};

use log::{LevelFilter, Log, Metadata, Record, set_logger, set_max_level};

struct Written(Mutex<Vec<String>>);

static WRITTEN: Written = Written(Mutex::new(Vec::new()));
static LISTEN: Once = Once::new();

impl Log for Written {
    fn enabled(&self, _: &Metadata<'_>) -> bool {
        true
    }

    fn log(&self, record: &Record<'_>) {
        self.0
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .push(record.args().to_string());
    }

    fn flush(&self) {}
}

pub fn written_lines() -> Vec<String> {
    LISTEN.call_once(|| {
        set_logger(&WRITTEN).unwrap();
        set_max_level(LevelFilter::Info);
    });
    WRITTEN
        .0
        .lock()
        .unwrap_or_else(PoisonError::into_inner)
        .clone()
}
