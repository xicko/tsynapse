use std::sync::{
    OnceLock,
    atomic::{AtomicUsize, Ordering},
};

use tauri::{
    AppHandle, Manager, PhysicalPosition, Wry, include_image,
    menu::{MenuBuilder, MenuItem, MenuItemBuilder},
    tray::{MouseButton, MouseButtonState, TrayIcon, TrayIconBuilder, TrayIconEvent},
};

use crate::{
    errand::Errands,
    error::Result,
    menu::{COPIED, OPEN, QUIT, item},
    panel, window,
};

const ICON: &str = "tray";
const NAME: &str = "tsynapse";
const AGENTS: &str = "page agents";
const LEFT_CLICK_OPENS_THE_PANEL: bool = cfg!(target_os = "macos");

#[derive(Default)]
pub struct Requests {
    waiting: AtomicUsize,
    entry: OnceLock<MenuItem<Wry>>,
}

pub fn create(app: &AppHandle, visible: bool) -> Result<()> {
    let open = MenuItemBuilder::with_id(OPEN, "Open tsynapse").build(app)?;
    let quit = MenuItemBuilder::with_id(QUIT, "Quit tsynapse").build(app)?;
    let requests = MenuItemBuilder::with_id(AGENTS, sentence(0)).build(app)?;
    let mut menu = MenuBuilder::new(app).item(&open).item(&requests);
    if !LEFT_CLICK_OPENS_THE_PANEL {
        menu = menu.item(&MenuItemBuilder::with_id(COPIED, "Copied texts").build(app)?);
    }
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
    let builder = if cfg!(target_os = "macos") {
        TrayIconBuilder::with_id(ICON).icon_templated(include_image!("icons/tray-template.png"))
    } else {
        TrayIconBuilder::with_id(ICON).icon(include_image!("icons/tray.png"))
    };
    builder
        .tooltip(NAME)
        .menu(&menu)
        .show_menu_on_left_click(false)
        .on_tray_icon_event(click)
        .build(app)?
        .set_visible(visible)?;
    if app.state::<Requests>().entry.set(requests).is_err() {
        log::error!("the icon was made twice");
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
    if let Some(entry) = requests.entry.get() {
        entry.set_text(sentence(waiting))?;
        entry.set_enabled(waiting > 0)?;
    }
    if let Some(icon) = app.tray_by_id(ICON) {
        let count = (waiting > 0).then(|| waiting.to_string());
        if cfg!(target_os = "macos") {
            icon.set_title(count)?;
        }
        let about = (waiting > 0).then(|| format!("{NAME}: {}", sentence(waiting)));
        icon.set_tooltip(Some(about.as_deref().unwrap_or(NAME)))?;
    }
    Ok(())
}

fn sentence(waiting: usize) -> String {
    match waiting {
        0 => "No agent waits for you".into(),
        1 => "1 request of an agent waits".into(),
        _ => format!("{waiting} requests of agents wait"),
    }
}

pub fn show_or_log(app: &AppHandle, visible: bool) {
    if let Err(error) = set_visible(app, visible) {
        log::error!("the tray icon could not be changed for the update: {error}");
    }
}

pub fn set_visible(app: &AppHandle, visible: bool) -> Result<()> {
    if let Some(icon) = app.tray_by_id(ICON) {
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
            panel::toggle(app);
        } else {
            window::show(app);
        }
    }
}

pub fn middle_of_the_icon(app: &AppHandle) -> Result<Option<PhysicalPosition<f64>>> {
    let Some(icon) = app.tray_by_id(ICON) else {
        return Ok(None);
    };
    Ok(icon.rect()?.map(|icon| {
        let corner = icon.position.to_physical::<f64>(1.0);
        let size = icon.size.to_physical::<f64>(1.0);
        PhysicalPosition::new(corner.x + size.width / 2.0, corner.y + size.height / 2.0)
    }))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_entry_says_how_many_wait() {
        assert_eq!(sentence(0), "No agent waits for you");
        assert_eq!(sentence(1), "1 request of an agent waits");
        assert_eq!(sentence(12), "12 requests of agents wait");
    }

    #[test]
    fn the_entry_opens_a_page_that_the_menu_knows() {
        assert!(Errands::load().unwrap().knows(AGENTS));
    }
}
