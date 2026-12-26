#[cfg(not(target_os = "macos"))]
#[path = "elsewhere.rs"]
mod system;
#[cfg(target_os = "macos")]
#[path = "mac.rs"]
mod system;

mod place;
pub mod shortcut;
mod stage;

use std::{
    sync::{Arc, Mutex, PoisonError},
    time::{Duration, Instant},
};

use tauri::{AppHandle, Manager, RunEvent, WebviewWindow, WindowEvent, async_runtime::spawn};
use tokio::time::sleep;

use self::stage::PanelWindow;
use crate::{
    clipboard, desktop::Desktop, errand::Errands, error::Result, page::Page, settings::Theme,
    window,
};

pub const LABEL: &str = "panel";
const PAGE_INSTEAD: &str = "page copied";
const REST: Duration = Duration::from_secs(60 * 60);
const FOCUS_SETTLES: Duration = Duration::from_millis(60);
const SAME_CLICK: Duration = Duration::from_millis(400);

pub struct Panel {
    page: Page,
    left_at: Mutex<Option<Instant>>,
}

impl Panel {
    pub fn new(app: AppHandle, desktop: Arc<Desktop>) -> Self {
        Self {
            page: Page::new(PanelWindow::new(app, desktop), REST),
            left_at: Mutex::default(),
        }
    }

    pub fn is_resting(&self) -> bool {
        self.page.is_resting()
    }

    fn leave(&self) {
        *self.left_at.lock().unwrap_or_else(PoisonError::into_inner) = Some(Instant::now());
        self.page.hide();
    }

    fn was_just_left(&self) -> bool {
        self.left_at
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .take()
            .is_some_and(|left_at| left_at.elapsed() < SAME_CLICK)
    }
}

pub fn is_possible() -> bool {
    !clipboard::is_closed_to_apps()
}

pub fn toggle(app: &AppHandle) {
    let Some(panel) = app.try_state::<Panel>() else {
        return;
    };
    let was_just_left = panel.was_just_left();
    if is_visible(app) {
        panel.page.hide();
    } else if !was_just_left {
        open(app, &panel);
    }
}

fn open(app: &AppHandle, panel: &Panel) {
    if app.state::<Arc<Desktop>>().settings().hub.is_none() {
        window::show(app);
    } else if is_possible() {
        panel.page.show();
    } else {
        window::show(app);
        app.state::<Errands>().send(PAGE_INSTEAD);
    }
}

pub fn hide(app: &AppHandle) {
    app.state::<Panel>().page.hide();
}

pub fn load_again(app: &AppHandle, theme: Theme) -> Result<()> {
    if let Some(window) = window_of(app) {
        window::set_theme(&window, theme)?;
        window.reload()?;
    }
    Ok(())
}

pub fn handle(app: &AppHandle, event: &RunEvent) {
    let RunEvent::WindowEvent { label, event, .. } = event else {
        return;
    };
    if label != LABEL {
        return;
    }
    match event {
        WindowEvent::Focused(false) => {
            spawn(leave_unless_it_comes_back(app.clone()));
        }
        WindowEvent::CloseRequested { api, .. } => {
            api.prevent_close();
            hide(app);
        }
        _ => {}
    }
}

async fn leave_unless_it_comes_back(app: AppHandle) {
    sleep(FOCUS_SETTLES).await;
    let is_left = window_of(&app).is_some_and(|window| {
        window.is_visible().unwrap_or_default() && !window.is_focused().unwrap_or_default()
    });
    if is_left {
        app.state::<Panel>().leave();
    }
}

fn is_visible(app: &AppHandle) -> bool {
    window_of(app).is_some_and(|window| window.is_visible().unwrap_or_default())
}

fn window_of(app: &AppHandle) -> Option<WebviewWindow> {
    app.get_webview_window(LABEL)
}
