use std::{
    sync::{Arc, Mutex, PoisonError},
    time::Duration,
};

use tauri::{AppHandle, Manager, Url, WebviewWindow};
use tokio::{
    sync::mpsc,
    time::{sleep, timeout},
};

use crate::{
    desktop::Desktop,
    downloads::Downloads,
    errand::Errands,
    error::Result,
    page::Stage,
    to_send::ToSend,
    window::{LABEL, bring_forward, create},
    words::Reason,
};

const MAY_LEAVE: &str = "dispatchEvent(new Event('beforeunload', { cancelable: true }))";
const ANSWER: Duration = Duration::from_secs(10);
#[cfg(target_os = "macos")]
const CLOSE_VIEW: &str = "dispatchEvent(new Event('close-view', { cancelable: true }))";
#[cfg(target_os = "macos")]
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
        let fills_a_mac_screen =
            cfg!(target_os = "macos") && window.is_fullscreen().unwrap_or_default();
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
        in_use(&self.app).await.is_some()
    }

    async fn close(&self) {
        let Some(window) = self.window() else {
            return;
        };
        self.left_at(window.url().ok());
        self.desktop.forget_page(LABEL);
        self.desktop.deliveries.stop_all();
        self.app.state::<Errands>().forget_page();
        self.app.state::<ToSend>().forget_shown();
        #[cfg(target_os = "linux")]
        crate::dead_page::end(&self.app, LABEL);
        if let Err(error) = window.destroy() {
            log::error!("the page could not be closed: {error}");
            return;
        }
        drop(window);
        if is_gone_soon(&self.app, LABEL).await {
            log::info!("nobody looked at the page, so it was closed until the window opens again");
        }
    }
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
    let window = app.get_webview_window(LABEL)?;
    if window.is_visible().unwrap_or(true) {
        return Some(Reason::WindowOpen);
    }
    let is_needed = app.state::<Downloads>().are_running() || !may_leave(&window).await;
    is_needed.then_some(Reason::PageUnfinished)
}

pub async fn may_leave(window: &WebviewWindow) -> bool {
    ask(window, MAY_LEAVE, ANSWER).await.unwrap_or_default()
}

#[cfg(target_os = "macos")]
pub async fn closed_a_view(window: &WebviewWindow) -> bool {
    ask(window, CLOSE_VIEW, QUICK_ANSWER).await == Some(false)
}

async fn ask(window: &WebviewWindow, question: &str, patience: Duration) -> Option<bool> {
    let (sender, mut answers) = mpsc::channel(1);
    let asked = window.eval_with_callback(question, move |answer| {
        let _ = sender.try_send(answer == "true");
    });
    asked.ok()?;
    timeout(patience, answers.recv()).await.ok().flatten()
}
