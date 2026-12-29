use std::{
    sync::{
        Arc,
        atomic::{AtomicBool, Ordering},
    },
    time::Duration,
};

use tauri::{AppHandle, Manager, WebviewWindow, async_runtime::spawn};
use tokio::time::timeout;

use crate::{
    desktop::Desktop,
    dialog::{Question, agrees},
    downloads::Downloads,
    stage,
    window::{self, LABEL},
    words::{self, Choice, words},
};

const PATIENCE: Duration = Duration::from_secs(3);

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Consent {
    Unneeded,
    Given,
    Refused,
}

#[derive(Clone, Copy)]
pub enum Way {
    Quit,
    Update,
}

#[derive(Clone, Copy, Default)]
struct Held {
    pages: bool,
    downloads: bool,
    fetches: bool,
}

#[derive(Default)]
pub struct Leaving {
    is_asking: AtomicBool,
}

struct Asking<'a>(&'a AtomicBool);

impl Leaving {
    fn begin(&self) -> Option<Asking<'_>> {
        let was_asking = self.is_asking.swap(true, Ordering::SeqCst);
        (!was_asking).then_some(Asking(&self.is_asking))
    }
}

impl Drop for Asking<'_> {
    fn drop(&mut self) {
        self.0.store(false, Ordering::SeqCst);
    }
}

pub fn quit(app: &AppHandle) {
    let app = app.clone();
    spawn(async move {
        if consent(&app, Way::Quit).await != Consent::Refused {
            app.exit(0);
        }
    });
}

pub fn reload(app: &AppHandle) {
    let Some(window) = window::in_front(app).or_else(|| app.get_webview_window(LABEL)) else {
        return;
    };
    let app = app.clone();
    spawn(async move {
        if may_reload(&app, &window).await
            && let Err(error) = window.reload()
        {
            log::error!("the page could not be loaded again: {error}");
        }
    });
}

async fn may_reload(app: &AppHandle, window: &WebviewWindow) -> bool {
    if !stage::would_lose_work(window).await {
        return true;
    }
    let leaving = app.state::<Leaving>();
    let Some(_asking) = leaving.begin() else {
        return false;
    };
    let leaving = &words().leaving;
    let Choice { title, no, yes } = leaving.reload;
    let question = Question {
        title,
        text: leaving.reload_loses.into(),
        no,
        yes,
    };
    agrees(app, Some(window), question).await
}

async fn held_by_pages(app: &AppHandle) -> Held {
    let mut pages = false;
    for window in window::all(app) {
        pages = pages || stage::would_lose_work(&window).await;
    }
    Held {
        pages,
        downloads: app.state::<Downloads>().are_running(),
        fetches: app.state::<Arc<Desktop>>().deliveries.is_fetching(),
    }
}

pub async fn consent(app: &AppHandle, way: Way) -> Consent {
    let leaving = app.state::<Leaving>();
    let Some(_asking) = leaving.begin() else {
        return Consent::Refused;
    };
    let desktop = Arc::clone(&app.state::<Arc<Desktop>>());
    let ends = timeout(PATIENCE, desktop.ends()).await.unwrap_or_default();
    let held = held_by_pages(app).await;
    let ends = with_files(ends, desktop.deliveries.under_way(), held, &words().leaving);
    let Some(text) = text_about(way, ends.as_deref(), &words().leaving) else {
        return Consent::Unneeded;
    };
    let window = window::to_ask_in(app);
    if let Some(window) = &window
        && let Err(error) = window::bring_forward(window)
    {
        log::warn!("the question may be behind other windows: {error}");
    }
    if agrees(app, window.as_ref(), question(way, text)).await {
        Consent::Given
    } else {
        Consent::Refused
    }
}

fn question(way: Way, text: String) -> Question {
    let leaving = &words().leaving;
    let Choice { title, no, yes } = match way {
        Way::Quit => &leaving.quit,
        Way::Update => &leaving.update,
    };
    Question {
        title,
        text,
        no,
        yes,
    }
}

fn with_files(
    ends: Option<Vec<String>>,
    under_way: usize,
    held: Held,
    leaving: &words::Leaving,
) -> Option<Vec<String>> {
    let mut ends = ends?;
    if under_way > 0 {
        ends.push((leaving.sends)(under_way));
    }
    if held.downloads {
        ends.push(leaving.downloads.into());
    }
    if held.fetches {
        ends.push(leaving.fetches.into());
    }
    if held.pages {
        ends.push(leaving.pages.into());
    }
    Some(ends)
}

fn text_about(way: Way, ends: Option<&[String]>, leaving: &words::Leaving) -> Option<String> {
    let what = match ends {
        Some([]) => return None,
        Some(work) => format!("{}\n\n• {}", leaving.ends, work.join("\n• ")),
        None => leaving.unchecked.into(),
    };
    Some(match way {
        Way::Quit => what,
        Way::Update => format!("{} {what}", leaving.starts_again),
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::words::Language;

    fn text_about(way: Way, ends: Option<&[String]>) -> Option<String> {
        super::text_about(way, ends, &Language::English.words().leaving)
    }

    #[test]
    fn nobody_is_asked_when_nothing_would_end() {
        for way in [Way::Quit, Way::Update] {
            assert_eq!(text_about(way, Some(&[])), None);
        }
    }

    #[test]
    fn the_question_names_everything_that_would_end() {
        let work = ["an agent at work in app".into(), "a file arrives".into()];
        assert_eq!(
            text_about(Way::Quit, Some(&work)).unwrap(),
            "This ends on this computer:\n\n• an agent at work in app\n• a file arrives"
        );
        let update = text_about(Way::Update, Some(&work)).unwrap();
        assert!(update.starts_with("The app starts again. This ends"));
    }

    #[test]
    fn a_file_that_the_app_sends_itself_is_named_too() {
        let work = |ends: &[&str], under_way| {
            let ends = Some(ends.iter().map(ToString::to_string).collect());
            let leaving = &Language::English.words().leaving;
            with_files(ends, under_way, Held::default(), leaving).unwrap()
        };
        assert!(work(&[], 0).is_empty());
        assert_eq!(work(&[], 1), ["a file is being sent"]);
        assert_eq!(
            work(&["a file arrives"], 2),
            ["a file arrives", "2 files are being sent"]
        );
    }

    #[test]
    fn what_a_page_holds_is_named_too() {
        let leaving = &Language::English.words().leaving;
        let named = |pages, downloads| {
            let held = Held {
                pages,
                downloads,
                fetches: downloads,
            };
            with_files(Some(Vec::new()), 0, held, leaving).unwrap()
        };
        assert!(named(false, false).is_empty());
        assert_eq!(
            named(true, true),
            [
                "a file is being downloaded",
                "a download, which goes on when the app is open again",
                "typed text or an upload in the app"
            ]
        );
    }

    #[test]
    fn a_node_that_does_not_answer_is_not_taken_for_idle() {
        let text = text_about(Way::Quit, None).unwrap();
        assert!(text.contains("could not be checked"), "{text}");
        assert!(!text.contains("  "));
    }

    #[test]
    fn a_second_press_asks_nothing_while_the_question_is_open() {
        let leaving = Leaving::default();
        let asking = leaving.begin();
        assert!(asking.is_some());
        assert!(leaving.begin().is_none());
        drop(asking);
        assert!(leaving.begin().is_some());
    }
}
