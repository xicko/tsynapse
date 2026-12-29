#[cfg(target_os = "macos")]
mod cascade;

use std::{sync::Arc, time::Duration};

use tauri::{
    AppHandle, Manager, RunEvent, Url, WebviewUrl, WindowEvent, async_runtime::spawn,
    utils::config::WindowConfig,
};
use tokio::time::sleep;

use crate::{
    desktop::Desktop,
    error::{Error, Result},
    stage, window,
};

const KIND: &str = "session";
const NEXT_LOOK: Duration = Duration::from_secs(5);

pub fn open(app: &AppHandle, session: &str) -> Result<()> {
    let label = label_of(session).ok_or(Error::NoSession)?;
    let address = window::page_address(app)?
        .join(&format!("agents/{session}"))
        .map_err(tauri::Error::InvalidUrl)?;
    let window = if let Some(window) = app.get_webview_window(&label) {
        let is_elsewhere = |shown: Url| !shown.as_str().contains(session);
        if window.url().is_ok_and(is_elsewhere) {
            window.navigate(address)?;
        }
        window
    } else {
        let config = WindowConfig {
            label,
            url: WebviewUrl::External(address),
            ..window::config(app, KIND)?
        };
        let window = window::build(app, &config, &app.state::<Arc<Desktop>>().settings())?;
        #[cfg(target_os = "macos")]
        cascade::step_aside(&window)?;
        window
    };
    Ok(window::bring_forward(&window)?)
}

pub fn handle(app: &AppHandle, event: &RunEvent) {
    if let RunEvent::WindowEvent {
        label,
        event: WindowEvent::CloseRequested { api, .. },
        ..
    } = event
        && is_one(label)
    {
        api.prevent_close();
        spawn(close(app.clone(), label.clone()));
    }
}

pub fn is_one(label: &str) -> bool {
    label
        .strip_prefix(KIND)
        .is_some_and(|rest| rest.starts_with('-'))
}

fn label_of(session: &str) -> Option<String> {
    let is_id = !session.is_empty()
        && session
            .chars()
            .all(|character| character.is_ascii_hexdigit() || character == '-');
    is_id.then(|| format!("{KIND}-{session}"))
}

async fn close(app: AppHandle, label: String) {
    let Some(window) = app.get_webview_window(&label) else {
        return;
    };
    let fills_a_mac_screen = window::fills_a_mac_screen(&window);
    let is_hidden = !fills_a_mac_screen && window.hide().is_ok();
    let holds = || {
        let (app, window) = (app.clone(), window.clone());
        async move { stage::holds_something(&app, &window).await }
    };
    let is_back = || window.is_visible().unwrap_or_default();
    let closed = if may_end(is_hidden, holds, is_back, NEXT_LOOK).await {
        stage::end(&app, &window)
    } else if fills_a_mac_screen {
        window.set_fullscreen(false)
    } else {
        Ok(())
    };
    if let Err(error) = closed {
        log::error!("the window of a session could not be closed: {error}");
    }
}

async fn may_end<Look: Future<Output = bool>>(
    is_hidden: bool,
    holds_something: impl Fn() -> Look,
    is_back: impl Fn() -> bool,
    next_look: Duration,
) -> bool {
    if !is_hidden {
        return !holds_something().await;
    }
    while holds_something().await {
        sleep(next_look).await;
        if is_back() {
            return false;
        }
    }
    !is_back()
}

#[cfg(test)]
mod tests {
    use std::{cell::Cell, future::ready};

    use tauri::async_runtime::block_on;

    use super::*;

    fn closes(looks_with_work: usize, back_at_look: Option<usize>) -> bool {
        let looks = Cell::new(0);
        let holds_something = || {
            looks.set(looks.get() + 1);
            ready(looks.get() <= looks_with_work)
        };
        let is_back = || back_at_look.is_some_and(|look| look <= looks.get());
        block_on(may_end(true, holds_something, is_back, Duration::ZERO))
    }

    #[test]
    fn a_window_closes_when_its_page_holds_nothing_more() {
        assert!(closes(0, None));
        assert!(closes(2, None));
    }

    #[test]
    fn a_window_that_opened_again_stays_open() {
        assert!(!closes(0, Some(1)), "during the only look");
        assert!(!closes(2, Some(1)), "while it had work");
        assert!(!closes(2, Some(3)), "during the last look");
    }

    #[test]
    fn a_window_that_still_shows_stays_while_its_page_holds_something() {
        for has_work in [true, false] {
            let looks = Cell::new(0);
            let holds_something = || {
                looks.set(looks.get() + 1);
                ready(has_work && looks.get() == 1)
            };
            let ends = block_on(may_end(false, holds_something, || true, Duration::ZERO));
            assert_eq!(ends, !has_work);
        }
    }

    #[test]
    fn only_the_id_of_a_session_opens_a_window() {
        let session = "01940000-0000-7000-8000-000000000001";
        let label = label_of(session).unwrap();
        assert!(is_one(&label));
        for other in ["", "../settings", "1?next=x", "main"] {
            assert_eq!(label_of(other), None, "{other}");
        }
    }

    #[test]
    fn the_other_windows_close_in_their_own_way() {
        assert!(!is_one(window::LABEL));
        assert!(!is_one(crate::panel::LABEL));
    }
}
