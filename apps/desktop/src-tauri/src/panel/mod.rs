#[cfg(not(target_os = "macos"))]
#[path = "elsewhere.rs"]
mod system;
#[cfg(target_os = "macos")]
#[path = "mac.rs"]
mod system;

mod front;
mod place;
pub mod shortcut;
mod stage;

use std::{
    sync::{Arc, Mutex, MutexGuard, PoisonError},
    time::{Duration, Instant},
};

use serde::{Deserialize, Serialize};
use tauri::{
    AppHandle, Manager, RunEvent, WebviewWindow, WindowEvent,
    async_runtime::{spawn, spawn_blocking},
};
use tokio::time::sleep;

pub use self::front::without_last_breaks;
use self::stage::PanelWindow;
use crate::{
    clipboard, desktop::Desktop, errand::Errands, error::Result, page::Page, settings::Theme,
    window,
};

pub const LABEL: &str = "panel";
const FOCUS_SETTLES: Duration = Duration::from_millis(60);
const SAME_CLICK: Duration = Duration::from_millis(400);

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Part {
    #[default]
    Now,
    Copied,
}

impl Part {
    fn other(self) -> Self {
        match self {
            Self::Now => Self::Copied,
            Self::Copied => Self::Now,
        }
    }

    fn page_instead(self) -> &'static str {
        match self {
            Self::Now => "page agents",
            Self::Copied => "page copied",
        }
    }
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize)]
pub struct Opening {
    pub part: Part,
    pub times: u32,
}

impl Opening {
    pub fn next(self, part: Part) -> Self {
        Self {
            part,
            times: self.times.wrapping_add(1),
        }
    }
}

pub struct Panel {
    page: Page,
    left_at: Mutex<Option<Instant>>,
    front: Mutex<Option<front::Window>>,
}

impl Panel {
    pub fn new(app: AppHandle, desktop: Arc<Desktop>) -> Self {
        Self {
            page: Page::new(PanelWindow::new(app, desktop), window::REST),
            left_at: Mutex::default(),
            front: Mutex::default(),
        }
    }

    pub fn is_resting(&self) -> bool {
        self.page.is_resting()
    }

    fn leave(&self) {
        *self.left_at.lock().unwrap_or_else(PoisonError::into_inner) = Some(Instant::now());
        self.hide();
    }

    fn hide(&self) {
        self.front().take();
        self.page.hide();
    }

    fn front(&self) -> MutexGuard<'_, Option<front::Window>> {
        self.front.lock().unwrap_or_else(PoisonError::into_inner)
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

pub fn can_paste() -> bool {
    front::takes_keys()
}

pub fn toggle(app: &AppHandle, part: Part) {
    let Some(panel) = app.try_state::<Panel>() else {
        return;
    };
    let was_just_left = panel.was_just_left();
    let is_another_part = app.state::<Arc<Desktop>>().part_of_the_panel() != part;
    if is_another_part {
        open(app, &panel, part);
    } else if is_visible(app) {
        panel.hide();
    } else if !was_just_left {
        open(app, &panel, part);
    }
}

fn open(app: &AppHandle, panel: &Panel, part: Part) {
    let desktop = app.state::<Arc<Desktop>>();
    if desktop.settings().hub.is_none() {
        window::show(app);
    } else if is_possible() {
        if !is_visible(app) {
            *panel.front() = desktop.settings().allowed.paste.then(front::find).flatten();
        }
        desktop.open_the_panel_at(part, panel.front().is_some());
        panel.page.show();
    } else {
        window::show(app);
        app.state::<Errands>().send(part.page_instead());
    }
}

pub fn hide(app: &AppHandle) {
    app.state::<Panel>().hide();
}

pub fn is_about_to_paste(app: &AppHandle) -> bool {
    let may_paste = app.state::<Arc<Desktop>>().settings().allowed.paste;
    may_paste && has_the_focus(app) && app.state::<Panel>().front().is_some()
}

pub fn hide_and_paste(app: &AppHandle, put: u64) {
    let Some(front) = app.state::<Panel>().front().take() else {
        hide(app);
        return;
    };
    let (app, desktop) = (app.clone(), Arc::clone(&app.state::<Arc<Desktop>>()));
    spawn_blocking(move || {
        let is_still_copied = || desktop.still_has_text(put);
        if let Err(missed) = front::paste_into(&front, is_still_copied, || hide(&app)) {
            log::warn!("the chosen text is only in the clipboard: {missed}");
        }
    });
}

pub fn set_theme(app: &AppHandle, theme: Theme) -> Result<()> {
    match window_of(app) {
        Some(window) => window::set_theme(&window, theme),
        None => Ok(()),
    }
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

fn has_the_focus(app: &AppHandle) -> bool {
    window_of(app).is_some_and(|window| window.is_focused().unwrap_or_default())
}

fn window_of(app: &AppHandle) -> Option<WebviewWindow> {
    app.get_webview_window(LABEL)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn where_the_panel_cannot_open_a_page_that_the_menu_knows_does() {
        let errands = Errands::load().unwrap();
        for part in [Part::Now, Part::Copied] {
            assert!(errands.knows(part.page_instead()), "{part:?}");
        }
    }
}
