use std::{
    collections::HashMap,
    sync::{Mutex, MutexGuard, PoisonError},
    time::{Duration, Instant},
};

use tauri::{AppHandle, Manager, Webview, async_runtime::spawn};
use tokio::time::sleep;

use crate::covered::Covers;

const TOO_SOON: Duration = Duration::from_secs(10);

#[derive(Clone, Copy)]
struct End {
    loads_at: Instant,
    is_waiting: bool,
}

#[derive(Default)]
pub struct PageEnds(Mutex<HashMap<String, End>>);

impl PageEnds {
    fn note(&self, page: &str, now: Instant) -> Duration {
        let mut ends = self.lock();
        let is_too_soon = ends
            .get(page)
            .is_some_and(|before| now.saturating_duration_since(before.loads_at) < TOO_SOON);
        let pause = if is_too_soon {
            TOO_SOON
        } else {
            Duration::ZERO
        };
        let end = End {
            loads_at: now + pause,
            is_waiting: true,
        };
        ends.insert(page.to_owned(), end);
        pause
    }

    fn is_waiting(&self, page: &str) -> bool {
        self.lock().get(page).is_some_and(|end| end.is_waiting)
    }

    fn note_a_load(&self, page: &str) {
        if let Some(end) = self.lock().get_mut(page) {
            end.is_waiting = false;
        }
    }

    fn lock(&self) -> MutexGuard<'_, HashMap<String, End>> {
        self.0.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

pub fn note_a_load(app: &AppHandle, page: &str) {
    app.state::<PageEnds>().note_a_load(page);
}

pub fn load_again(page: &Webview) {
    if page.state::<Covers>().is_resting(page.label()) {
        return;
    }
    let page = page.clone();
    let pause = page.state::<PageEnds>().note(page.label(), Instant::now());
    log::warn!("the system ended the page, it is loaded again in {pause:?}");
    spawn(async move {
        sleep(pause).await;
        if page.state::<PageEnds>().is_waiting(page.label())
            && let Err(error) = page.reload()
        {
            log::error!("the page could not be loaded again: {error}");
        }
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    const LATER: Duration = Duration::from_mins(1);

    #[test]
    fn a_page_comes_back_at_once_unless_it_just_did() {
        let ends = PageEnds::default();
        let now = Instant::now();
        assert_eq!(ends.note("main", now), Duration::ZERO);
        assert_eq!(ends.note("panel", now), Duration::ZERO, "another page");
        assert_eq!(ends.note("main", now + TOO_SOON / 2), TOO_SOON);
        let loaded = now + TOO_SOON / 2 + TOO_SOON;
        assert_eq!(ends.note("main", loaded + TOO_SOON / 2), TOO_SOON);
        assert_eq!(ends.note("main", now + LATER), Duration::ZERO);
    }

    #[test]
    fn a_page_that_was_loaded_in_the_meantime_is_left_alone() {
        let ends = PageEnds::default();
        ends.note("main", Instant::now());
        assert!(ends.is_waiting("main"));
        ends.note_a_load("main");
        assert!(!ends.is_waiting("main") && !ends.is_waiting("panel"));
    }
}
