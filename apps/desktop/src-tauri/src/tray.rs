use std::sync::{
    Mutex, PoisonError,
    atomic::{AtomicUsize, Ordering},
};

use tauri::{
    AppHandle, Manager, Wry, include_image,
    menu::{Menu, MenuBuilder, MenuItem, MenuItemBuilder},
    tray::{MouseButton, MouseButtonState, TrayIcon, TrayIconBuilder, TrayIconEvent},
};

use crate::{
    errand::Errands,
    error::Result,
    menu::{COPIED, OPEN, PANEL, QUIT, item},
    panel::{self, Part},
    window,
    words::words,
};

const ICON: &str = "tray";
const NAME: &str = "tsynapse";
const AGENTS: &str = "page agents";
const LEFT_CLICK_OPENS_THE_PANEL: bool = cfg!(target_os = "macos");

#[derive(Default)]
pub struct Requests {
    waiting: AtomicUsize,
    entry: Mutex<Option<MenuItem<Wry>>>,
}

impl Requests {
    fn keep(&self, entry: MenuItem<Wry>) {
        *self.entry.lock().unwrap_or_else(PoisonError::into_inner) = Some(entry);
    }

    fn entry(&self) -> Option<MenuItem<Wry>> {
        let entry = self.entry.lock().unwrap_or_else(PoisonError::into_inner);
        entry.clone()
    }
}

fn menu(app: &AppHandle) -> Result<Menu<Wry>> {
    let words = words();
    let open = MenuItemBuilder::with_id(OPEN, words.tray.open).build(app)?;
    let quit = MenuItemBuilder::with_id(QUIT, words.quit).build(app)?;
    let requests = MenuItemBuilder::with_id(AGENTS, (words.tray.requests)(0)).build(app)?;
    let mut menu = MenuBuilder::new(app).item(&open).item(&requests);
    if !LEFT_CLICK_OPENS_THE_PANEL {
        menu = menu.item(&MenuItemBuilder::with_id(PANEL, words.tray.panel).build(app)?);
    }
    menu = menu.item(&MenuItemBuilder::with_id(COPIED, words.tray.copied).build(app)?);
    menu = menu.separator();
    let errands = app.state::<Errands>();
    for new in &errands.menu.new {
        menu = menu.item(&item(app, new, false)?);
    }
    let menu = menu
        .separator()
        .item(&item(app, &errands.menu.settings, false)?)
        .item(&quit)
        .build()?;
    app.state::<Requests>().keep(requests);
    Ok(menu)
}

pub fn create(app: &AppHandle, visible: bool) -> Result<()> {
    let builder = if cfg!(target_os = "macos") {
        TrayIconBuilder::with_id(ICON).icon_templated(include_image!("icons/tray-template.png"))
    } else {
        TrayIconBuilder::with_id(ICON).icon(include_image!("icons/tray.png"))
    };
    builder
        .tooltip(NAME)
        .menu(&menu(app)?)
        .show_menu_on_left_click(false)
        .on_tray_icon_event(click)
        .build(app)?
        .set_visible(visible)?;
    show_requests(app)
}

pub fn rename(app: &AppHandle) -> Result<()> {
    if let Some(icon) = icon(app) {
        icon.set_menu(Some(menu(app)?))?;
    }
    show_requests(app)
}

pub fn about_requests(app: AppHandle) -> impl Fn(usize) + Send + Sync + 'static {
    move |waiting| {
        let before = app
            .state::<Requests>()
            .waiting
            .swap(waiting, Ordering::SeqCst);
        if before == waiting {
            return;
        }
        let owner = app.clone();
        let shown = app.run_on_main_thread(move || {
            if let Err(error) = show_requests(&owner) {
                log::error!("the icon does not show the requests: {error}");
            }
        });
        if let Err(error) = shown {
            log::error!("the icon does not show the requests: {error}");
        }
    }
}

fn show_requests(app: &AppHandle) -> Result<()> {
    let requests = app.state::<Requests>();
    let waiting = requests.waiting.load(Ordering::SeqCst);
    let sentence = (words().tray.requests)(waiting);
    if let Some(entry) = requests.entry() {
        entry.set_text(&sentence)?;
        entry.set_enabled(waiting > 0)?;
    }
    if let Some(icon) = icon(app) {
        let count = (waiting > 0).then(|| waiting.to_string());
        if cfg!(target_os = "macos") {
            icon.set_title(count)?;
        }
        let about = (waiting > 0).then(|| format!("{NAME}: {sentence}"));
        icon.set_tooltip(Some(about.as_deref().unwrap_or(NAME)))?;
    }
    Ok(())
}

pub fn show_or_log(app: &AppHandle, visible: bool) {
    if let Err(error) = set_visible(app, visible) {
        log::error!("the tray icon could not be changed for the update: {error}");
    }
}

pub fn set_visible(app: &AppHandle, visible: bool) -> Result<()> {
    if let Some(icon) = icon(app) {
        icon.set_visible(visible)?;
    }
    Ok(())
}

fn click(icon: &TrayIcon, event: TrayIconEvent) {
    if let TrayIconEvent::Click {
        button: MouseButton::Left,
        button_state: MouseButtonState::Up,
        ..
    } = event
    {
        let app = icon.app_handle();
        if LEFT_CLICK_OPENS_THE_PANEL {
            panel::toggle(app, Part::Now);
        } else {
            window::show(app);
        }
    }
}

pub fn icon(app: &AppHandle) -> Option<TrayIcon> {
    app.tray_by_id(ICON)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::words::Language;

    #[test]
    fn the_entry_says_how_many_wait() {
        let sentence = Language::English.words().tray.requests;
        assert_eq!(sentence(0), "No agent waits for you");
        assert_eq!(sentence(1), "1 request of an agent waits");
        assert_eq!(sentence(12), "12 requests of agents wait");
    }

    #[test]
    fn the_entry_opens_a_page_that_the_menu_knows() {
        assert!(Errands::load().unwrap().knows(AGENTS));
    }
}
