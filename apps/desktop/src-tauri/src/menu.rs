use tauri::{
    AppHandle, Manager, Wry,
    menu::{MenuEvent, MenuItem, MenuItemBuilder},
};

use crate::{
    errand::{Entry, Errands},
    error::Result,
    leaving,
    panel::{self, Part},
    window,
};

pub const OPEN: &str = "open";
pub const PANEL: &str = "panel";
pub const COPIED: &str = "copied texts";
pub const QUIT: &str = "quit";
const RELOAD: &str = "reload";
#[cfg(target_os = "macos")]
const CLOSE: &str = "close";

pub fn item(app: &AppHandle, errand: &Entry, with_keys: bool) -> Result<MenuItem<Wry>> {
    let mut item = MenuItemBuilder::with_id(&errand.id, &errand.title);
    if let Some(key) = errand.key.as_ref().filter(|_| with_keys) {
        item = item.accelerator(format!("CmdOrCtrl+{key}"));
    }
    Ok(item.build(app)?)
}

pub fn choose(app: &AppHandle, event: MenuEvent) {
    match event.id().as_ref() {
        OPEN => window::show(app),
        PANEL => panel::toggle(app, Part::Now),
        COPIED => panel::toggle(app, Part::Copied),
        QUIT => leaving::quit(app),
        RELOAD => window::reload(app),
        #[cfg(target_os = "macos")]
        CLOSE => close(app),
        id => {
            let errands = app.state::<Errands>();
            if errands.knows(id) {
                window::show(app);
                errands.send(id);
            }
        }
    }
}

#[cfg(target_os = "macos")]
fn close(app: &AppHandle) {
    use tauri::async_runtime;

    use crate::stage;

    let mut windows = app.webview_windows().into_values();
    let Some(in_front) = windows.find(|window| window.is_focused().unwrap_or_default()) else {
        return;
    };
    async_runtime::spawn(async move {
        if in_front.label() == window::LABEL && stage::closed_a_view(&in_front).await {
            return;
        }
        if let Err(error) = in_front.close() {
            log::error!("the window could not be closed: {error}");
        }
    });
}

#[cfg(target_os = "macos")]
pub fn create(app: &AppHandle) -> Result<()> {
    use tauri::menu::{
        AboutMetadata, HELP_SUBMENU_ID, MenuBuilder, SubmenuBuilder, WINDOW_SUBMENU_ID,
    };

    let errands = app.state::<Errands>();
    let list = &errands.menu;
    let about = AboutMetadata {
        name: Some(app.package_info().name.clone()),
        version: Some(app.package_info().version.to_string()),
        ..AboutMetadata::default()
    };
    let quit = MenuItemBuilder::with_id(QUIT, "Quit tsynapse")
        .accelerator("CmdOrCtrl+Q")
        .build(app)?;
    let program = SubmenuBuilder::new(app, &app.package_info().name)
        .about(Some(about))
        .separator()
        .item(&item(app, &list.settings, true)?)
        .separator()
        .services()
        .separator()
        .hide()
        .hide_others()
        .show_all()
        .separator()
        .item(&quit)
        .build()?;
    let mut file = SubmenuBuilder::new(app, "File");
    for new in &list.new {
        file = file.item(&item(app, new, true)?);
    }
    let close = MenuItemBuilder::with_id(CLOSE, "Close")
        .accelerator("CmdOrCtrl+W")
        .build(app)?;
    let edit = SubmenuBuilder::new(app, "Edit")
        .undo()
        .redo()
        .separator()
        .cut()
        .copy()
        .paste()
        .select_all()
        .build()?;
    let mut view = SubmenuBuilder::new(app, "View");
    for part in &list.view {
        view = view.item(&item(app, part, true)?);
    }
    let reload = MenuItemBuilder::with_id(RELOAD, "Reload")
        .accelerator("CmdOrCtrl+R")
        .build(app)?;
    view = view.separator();
    for size in &list.size {
        view = view.item(&item(app, size, true)?);
    }
    let mut pages = SubmenuBuilder::new(app, "Go")
        .item(&item(app, &list.back, true)?)
        .separator();
    for page in &list.pages {
        pages = pages.item(&item(app, page, true)?);
    }
    let windows = SubmenuBuilder::with_id(app, WINDOW_SUBMENU_ID, "Window")
        .minimize()
        .maximize()
        .separator()
        .bring_all_to_front()
        .build()?;
    let help = SubmenuBuilder::with_id(app, HELP_SUBMENU_ID, "Help")
        .item(&item(app, &list.help, true)?)
        .build()?;
    let menu = MenuBuilder::new(app)
        .item(&program)
        .item(&file.separator().item(&close).build()?)
        .item(&edit)
        .item(
            &view
                .separator()
                .item(&reload)
                .separator()
                .fullscreen()
                .build()?,
        )
        .item(&pages.build()?)
        .item(&windows)
        .item(&help)
        .build()?;
    app.set_menu(menu)?;
    Ok(())
}
