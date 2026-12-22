use tauri::{
    AppHandle, include_image,
    menu::{MenuBuilder, MenuEvent, MenuItemBuilder},
    tray::{MouseButton, MouseButtonState, TrayIcon, TrayIconBuilder, TrayIconEvent},
};

use crate::{error::Result, window};

const ICON: &str = "tray";
const OPEN: &str = "open";
const QUIT: &str = "quit";

pub fn create(app: &AppHandle, visible: bool) -> Result<()> {
    let open = MenuItemBuilder::with_id(OPEN, "Open tsynapse").build(app)?;
    let quit = MenuItemBuilder::with_id(QUIT, "Quit tsynapse").build(app)?;
    let menu = MenuBuilder::new(app)
        .item(&open)
        .separator()
        .item(&quit)
        .build()?;
    let builder = if cfg!(target_os = "macos") {
        TrayIconBuilder::with_id(ICON).icon_templated(include_image!("icons/tray-template.png"))
    } else {
        TrayIconBuilder::with_id(ICON).icon(include_image!("icons/tray.png"))
    };
    builder
        .tooltip("tsynapse")
        .menu(&menu)
        .show_menu_on_left_click(cfg!(target_os = "macos"))
        .on_menu_event(choose)
        .on_tray_icon_event(click)
        .build(app)?
        .set_visible(visible)?;
    Ok(())
}

pub fn set_visible(app: &AppHandle, visible: bool) -> Result<()> {
    if let Some(icon) = app.tray_by_id(ICON) {
        icon.set_visible(visible)?;
    }
    Ok(())
}

fn choose(app: &AppHandle, event: MenuEvent) {
    match event.id().as_ref() {
        OPEN => window::show(app),
        QUIT => app.exit(0),
        _ => {}
    }
}

fn click(icon: &TrayIcon, event: TrayIconEvent) {
    if let TrayIconEvent::Click {
        button: MouseButton::Left,
        button_state: MouseButtonState::Up,
        ..
    } = event
        && !cfg!(target_os = "macos")
    {
        window::show(icon.app_handle());
    }
}
