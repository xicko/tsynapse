use std::{sync::Arc, time::Duration};

use tauri::{
    AppHandle, Manager, RunEvent, WebviewUrl, WindowEvent, async_runtime::spawn,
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
        if !window.url()?.as_str().contains(session) {
            window.navigate(address)?;
        }
        window
    } else {
        let config = WindowConfig {
            label,
            url: WebviewUrl::External(address),
            ..window::config(app, KIND)?
        };
        window::build(app, &config, &app.state::<Arc<Desktop>>().settings())?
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
    let is_hidden = !window.is_fullscreen().unwrap_or_default() && window.hide().is_ok();
    while stage::holds_something(&app, &window).await {
        sleep(NEXT_LOOK).await;
        if is_hidden && window.is_visible().unwrap_or_default() {
            return;
        }
    }
    if let Err(error) = stage::end(&app, &window) {
        log::error!("the window of a session could not be closed: {error}");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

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
