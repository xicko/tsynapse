use std::{
    sync::{Arc, Mutex, PoisonError},
    time::Duration,
};

use tauri::{AppHandle, Manager, Url, WebviewWindow};
use tokio::{
    sync::mpsc,
    time::{sleep, timeout},
};

#[cfg(target_os = "macos")]
use crate::covered::Covers;
use crate::{
    desktop::Desktop,
    downloads::Downloads,
    errand::Errands,
    error::Result,
    page::Stage,
    to_send::ToSend,
    window::{self, LABEL, bring_forward, create},
    words::Reason,
};

const MAY_LEAVE: &str = "dispatchEvent(new Event('beforeunload', { cancelable: true }))";
const ANSWER: Duration = Duration::from_secs(10);
const LOSE_WORK: &str = "dispatchEvent(new Event('lose-work', { cancelable: true }))";
const ASK_UPDATE: &str = "dispatchEvent(new Event('ask-update', { cancelable: true }))";
#[cfg(target_os = "macos")]
const CLOSE_VIEW: &str = "dispatchEvent(new Event('close-view', { cancelable: true }))";
#[cfg(target_os = "macos")]
const MAY_REST: &str = "dispatchEvent(new Event('may-rest', { cancelable: true }))";
const QUICK_ANSWER: Duration = Duration::from_secs(1);
const GONE: Duration = Duration::from_secs(10);
const NEXT_LOOK: Duration = Duration::from_millis(20);

pub struct MainWindow {
    app: AppHandle,
    desktop: Arc<Desktop>,
    left_at: Mutex<Option<Url>>,
}

impl MainWindow {
    pub fn new(app: AppHandle, desktop: Arc<Desktop>) -> Self {
        Self {
            app,
            desktop,
            left_at: Mutex::default(),
        }
    }

    fn window(&self) -> Option<WebviewWindow> {
        self.app.get_webview_window(LABEL)
    }

    fn open(&self) -> Result<()> {
        let window = if let Some(window) = self.window() {
            window
        } else {
            let address = self.left_at(None);
            create(&self.app, &self.desktop.settings(), address)?
        };
        Ok(bring_forward(&window)?)
    }

    fn left_at(&self, new: Option<Url>) -> Option<Url> {
        let mut left_at = self.left_at.lock().unwrap_or_else(PoisonError::into_inner);
        std::mem::replace(&mut left_at, new)
    }
}

impl Stage for MainWindow {
    async fn show(&self) {
        if let Err(error) = self.open() {
            log::error!("the window could not be shown: {error}");
        }
    }

    async fn hide(&self) -> bool {
        let Some(window) = self.window() else {
            return false;
        };
        let fills_a_mac_screen = window::fills_a_mac_screen(&window);
        let hidden = if fills_a_mac_screen {
            window.set_fullscreen(false)
        } else {
            window.hide()
        };
        if let Err(error) = hidden {
            log::error!("the window could not be hidden: {error}");
            return false;
        }
        !fills_a_mac_screen
    }

    async fn would_lose_something(&self) -> bool {
        match self.window() {
            Some(window) => {
                window.is_visible().unwrap_or(true) || holds_something(&self.app, &window).await
            }
            None => false,
        }
    }

    async fn close(&self) {
        let Some(window) = self.window() else {
            return;
        };
        self.left_at(window.url().ok());
        if let Err(error) = end(&self.app, &window) {
            log::error!("the page could not be closed: {error}");
            return;
        }
        drop(window);
        if is_gone_soon(&self.app, LABEL).await {
            log::info!("nobody looked at the page, so it was closed until the window opens again");
        }
    }
}

pub fn end(app: &AppHandle, window: &WebviewWindow) -> tauri::Result<()> {
    forget_page(app, window.label());
    #[cfg(target_os = "linux")]
    crate::dead_page::end(app, window.label());
    window.destroy()
}

pub fn forget_page(app: &AppHandle, page: &str) {
    app.state::<Arc<Desktop>>().forget_page(page);
    app.state::<Errands>().forget_page(page);
    forget_files(app, page);
}

pub fn forget_files(app: &AppHandle, page: &str) {
    app.state::<Arc<Desktop>>().deliveries.stop_page(page);
    app.state::<ToSend>().forget_shown(page);
}

pub async fn is_gone_soon(app: &AppHandle, label: &str) -> bool {
    let gone = async {
        while app.get_webview_window(label).is_some() {
            sleep(NEXT_LOOK).await;
        }
    };
    let is_gone = timeout(GONE, gone).await.is_ok();
    if !is_gone {
        log::error!("the page did not close");
    }
    is_gone
}

pub async fn in_use(app: &AppHandle) -> Option<Reason> {
    let is_shown = |window: WebviewWindow| window.is_visible().unwrap_or(true);
    let is_put_away = |window: WebviewWindow| window::is_put_away(&window);
    if window::all(app).any(is_shown) || window::besides_the_panel(app).any(is_put_away) {
        return Some(Reason::WindowOpen);
    }
    for window in window::all(app) {
        if holds_something(app, &window).await {
            return Some(Reason::PageUnfinished);
        }
    }
    None
}

pub async fn holds_something(app: &AppHandle, window: &WebviewWindow) -> bool {
    app.state::<Downloads>().are_running()
        || app.state::<Arc<Desktop>>().deliveries.is_fetching()
        || !may_leave(window).await
}

pub async fn may_leave(window: &WebviewWindow) -> bool {
    ask(window, MAY_LEAVE, ANSWER).await.unwrap_or_default()
}

pub async fn would_lose_work(window: &WebviewWindow) -> bool {
    ask(window, LOSE_WORK, QUICK_ANSWER).await != Some(true)
}

pub async fn asks_about_the_update(app: &AppHandle) -> bool {
    let Some(window) = app.get_webview_window(LABEL) else {
        return false;
    };
    window.is_visible().unwrap_or_default()
        && !window.is_minimized().unwrap_or_default()
        && ask(&window, ASK_UPDATE, QUICK_ANSWER).await == Some(false)
}

#[cfg(target_os = "macos")]
pub async fn closed_a_view(window: &WebviewWindow) -> bool {
    ask(window, CLOSE_VIEW, QUICK_ANSWER).await == Some(false)
}

#[cfg(target_os = "macos")]
pub async fn may_rest(app: &AppHandle, window: &WebviewWindow) -> bool {
    !app.state::<Downloads>().are_running()
        && app.state::<Arc<Desktop>>().deliveries.under_way() == 0
        && ask(window, MAY_REST, ANSWER).await == Some(false)
}

async fn ask(window: &WebviewWindow, question: &str, patience: Duration) -> Option<bool> {
    #[cfg(target_os = "macos")]
    if window.state::<Covers>().is_resting(window.label()) {
        return Some(true);
    }
    let (sender, mut answers) = mpsc::channel(1);
    let asked = window.eval_with_callback(question, move |answer| {
        let _ = sender.try_send(answer == "true");
    });
    asked.ok()?;
    timeout(patience, answers.recv()).await.ok().flatten()
}
