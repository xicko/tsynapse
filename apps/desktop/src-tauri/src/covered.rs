mod sight;

use std::{
    collections::HashMap,
    sync::{Mutex, MutexGuard, PoisonError},
    time::Duration,
};

use tauri::{AppHandle, Manager, WebviewWindow, async_runtime::spawn};
use tokio::time::sleep;

use crate::{stage, window};

pub use sight::listen;

const PATIENCE: Duration = Duration::from_mins(60);
const NEXT_LOOK: Duration = Duration::from_mins(1);

#[derive(Debug, PartialEq, Eq)]
enum Step {
    Nothing,
    Wait(u64),
    Load,
}

#[derive(Default)]
struct Cover {
    turn: u64,
    is_covered: bool,
    is_resting: bool,
}

#[derive(Default)]
pub struct Covers(Mutex<HashMap<String, Cover>>);

impl Covers {
    pub fn is_resting(&self, page: &str) -> bool {
        self.lock().get(page).is_some_and(|cover| cover.is_resting)
    }

    fn note(&self, page: &str, is_covered: bool) -> Step {
        let mut covers = self.lock();
        let cover = covers.entry(page.to_owned()).or_default();
        if cover.is_covered == is_covered {
            return Step::Nothing;
        }
        cover.is_covered = is_covered;
        cover.turn += 1;
        if is_covered {
            Step::Wait(cover.turn)
        } else if std::mem::take(&mut cover.is_resting) {
            Step::Load
        } else {
            Step::Nothing
        }
    }

    fn is_still_covered(&self, page: &str, turn: u64) -> bool {
        self.lock()
            .get(page)
            .is_some_and(|cover| cover.is_covered && cover.turn == turn)
    }

    fn begin_rest(&self, page: &str, turn: u64) -> bool {
        let mut covers = self.lock();
        let cover = covers.get_mut(page).filter(|cover| cover.turn == turn);
        cover.is_some_and(|cover| {
            cover.is_resting = cover.is_covered;
            cover.is_resting
        })
    }

    fn end_rest(&self, page: &str) {
        if let Some(cover) = self.lock().get_mut(page) {
            cover.is_resting = false;
        }
    }

    fn keep_only(&self, pages: &[String]) {
        self.lock().retain(|page, _| pages.contains(page));
    }

    fn lock(&self) -> MutexGuard<'_, HashMap<String, Cover>> {
        self.0.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

fn look(app: &AppHandle) {
    let Some(covers) = app.try_state::<Covers>() else {
        return;
    };
    let windows: Vec<_> = window::besides_the_panel(app).collect();
    let pages: Vec<_> = windows.iter().map(|one| one.label().to_owned()).collect();
    covers.keep_only(&pages);
    for window in windows {
        let Some(is_seen) = sight::is_seen(&window) else {
            continue;
        };
        match covers.note(window.label(), !is_seen) {
            Step::Nothing => {}
            Step::Wait(turn) => {
                spawn(rest_later(app.clone(), window.label().to_owned(), turn));
            }
            Step::Load => {
                if let Err(error) = window.reload() {
                    log::error!("the page did not come back: {error}");
                }
            }
        }
    }
}

async fn rest_later(app: AppHandle, page: String, turn: u64) {
    sleep(PATIENCE).await;
    loop {
        if !app.state::<Covers>().is_still_covered(&page, turn) {
            return;
        }
        let Some(window) = app.get_webview_window(&page) else {
            return;
        };
        if stage::may_rest(&app, &window).await {
            rest(window, turn);
            return;
        }
        sleep(NEXT_LOOK).await;
    }
}

fn rest(window: WebviewWindow, turn: u64) {
    let there = window.clone();
    let asked = window.run_on_main_thread(move || {
        let covers = there.state::<Covers>();
        if !covers.begin_rest(there.label(), turn) {
            return;
        }
        if sight::end_process_of(&there) {
            stage::forget_page(there.app_handle(), there.label());
            log::info!("nobody saw the page for a while, so it is closed until it is seen again");
        } else {
            covers.end_rest(there.label());
            log::warn!("the page of a covered window could not be closed");
        }
    });
    if let Err(error) = asked {
        log::error!("the page of a covered window stays: {error}");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_rests_only_while_it_is_covered_and_comes_back_once() {
        let covers = Covers::default();
        assert_eq!(covers.note("main", false), Step::Nothing);
        assert_eq!(covers.note("main", true), Step::Wait(1));
        assert_eq!(covers.note("main", true), Step::Nothing, "told twice");
        assert!(covers.is_still_covered("main", 1));
        assert!(covers.begin_rest("main", 1));
        assert!(covers.is_resting("main") && !covers.is_resting("session-1"));
        assert_eq!(covers.note("main", false), Step::Load);
        assert!(!covers.is_resting("main"));
        assert_eq!(covers.note("main", false), Step::Nothing);
    }

    #[test]
    fn a_page_that_was_seen_in_between_waits_anew() {
        let covers = Covers::default();
        assert_eq!(covers.note("main", true), Step::Wait(1));
        assert_eq!(covers.note("main", false), Step::Nothing);
        assert!(!covers.is_still_covered("main", 1));
        assert!(!covers.begin_rest("main", 1), "seen at the last moment");
        assert_eq!(covers.note("main", true), Step::Wait(3));
        assert!(!covers.is_still_covered("main", 1), "the earlier wait ends");
        assert!(!covers.begin_rest("main", 1));
        assert!(covers.begin_rest("main", 3));
    }

    #[test]
    fn a_page_that_could_not_be_closed_is_not_loaded_again() {
        let covers = Covers::default();
        covers.note("main", true);
        assert!(covers.begin_rest("main", 1));
        covers.end_rest("main");
        assert_eq!(covers.note("main", false), Step::Nothing);
    }

    #[test]
    fn a_window_that_is_gone_is_forgotten() {
        let covers = Covers::default();
        covers.note("session-1", true);
        covers.keep_only(&["main".to_owned()]);
        assert!(!covers.is_still_covered("session-1", 1));
        assert!(!covers.begin_rest("session-1", 1));
    }
}
