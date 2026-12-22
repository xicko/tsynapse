use std::ffi::OsStr;

use tauri::{
    AppHandle, Manager, RunEvent, Theme as WindowTheme, Url, WebviewWindow, WebviewWindowBuilder,
    WindowEvent,
    webview::{Color, NewWindowResponse, PermissionKind, PermissionResponse},
};
use tauri_plugin_opener::OpenerExt;

use crate::{
    address::{Destination, destination},
    downloads::Downloads,
    error::Result,
    settings::Theme,
};

pub const LABEL: &str = "main";
pub const HIDDEN: &str = "--hidden";

pub fn create(app: &AppHandle, theme: Theme) -> Result<WebviewWindow> {
    let config = app
        .config()
        .app
        .windows
        .iter()
        .find(|window| window.label == LABEL)
        .ok_or(tauri::Error::WindowNotFound)?;
    let page = page_address(app)?;
    let navigating = (app.clone(), page.clone());
    let opening = (app.clone(), page);
    let downloads = Downloads::default();
    let window = WebviewWindowBuilder::from_config(app, config)?
        .theme(Some(window_theme(theme)))
        .background_color(background(theme))
        .on_navigation(move |url| follow(&navigating.0, url, &navigating.1))
        .on_new_window(move |url, _| {
            if destination(&url, &opening.1) == Destination::Browser {
                open_in_browser(&opening.0, &url);
            }
            NewWindowResponse::Deny
        })
        .on_download(move |webview, event| {
            downloads.follow(webview.app_handle(), event);
            true
        })
        .on_permission_request(|_, kind| match kind {
            PermissionKind::ClipboardRead => PermissionResponse::Default,
            _ => PermissionResponse::Deny,
        })
        .build()?;
    Ok(window)
}

pub fn show(app: &AppHandle) {
    let Some(window) = app.get_webview_window(LABEL) else {
        return;
    };
    let shown = window
        .show()
        .and_then(|()| window.unminimize())
        .and_then(|()| window.set_focus());
    if let Err(error) = shown {
        log::error!("the window could not be shown: {error}");
    }
}

fn hide(app: &AppHandle) {
    let Some(window) = app.get_webview_window(LABEL) else {
        return;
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
    }
}

pub fn set_theme(window: &WebviewWindow, theme: Theme) -> Result<()> {
    window.set_theme(Some(window_theme(theme)))?;
    window.set_background_color(Some(background(theme)))?;
    Ok(())
}

#[cfg(target_os = "macos")]
pub fn load_again(page: &tauri::Webview) {
    log::warn!("the system ended the page, it is loaded again");
    if let Err(error) = page.reload() {
        log::error!("the page could not be loaded again: {error}");
    }
}

pub fn is_in_front(app: &AppHandle) -> bool {
    app.get_webview_window(LABEL).is_some_and(|window| {
        window.is_visible().unwrap_or_default() && window.is_focused().unwrap_or_default()
    })
}

pub fn starts_hidden(arguments: impl IntoIterator<Item = impl AsRef<OsStr>>) -> bool {
    arguments
        .into_iter()
        .any(|argument| argument.as_ref() == HIDDEN)
}

pub fn closing_quits(tray: bool, has_dock: bool) -> bool {
    !tray && !has_dock
}

pub fn handle(app: &AppHandle, event: &RunEvent, tray: impl Fn() -> bool) {
    match event {
        RunEvent::WindowEvent {
            label,
            event: WindowEvent::CloseRequested { api, .. },
            ..
        } if label == LABEL && !closing_quits(tray(), cfg!(target_os = "macos")) => {
            api.prevent_close();
            hide(app);
        }
        #[cfg(target_os = "macos")]
        RunEvent::Reopen { .. } => show(app),
        _ => {}
    }
}

fn page_address(app: &AppHandle) -> Result<Url> {
    if tauri::is_dev()
        && let Some(address) = &app.config().build.dev_url
    {
        return Ok(address.clone());
    }
    let address = if cfg!(windows) {
        "http://tauri.localhost"
    } else {
        "tauri://localhost"
    };
    Ok(Url::parse(address).map_err(tauri::Error::InvalidUrl)?)
}

fn follow(app: &AppHandle, url: &Url, page: &Url) -> bool {
    match destination(url, page) {
        Destination::App => true,
        Destination::Browser => {
            open_in_browser(app, url);
            false
        }
        Destination::Nowhere => false,
    }
}

fn open_in_browser(app: &AppHandle, url: &Url) {
    if let Err(error) = app.opener().open_url(url.as_str(), None::<&str>) {
        log::error!("a link could not be opened: {error}");
    }
}

fn window_theme(theme: Theme) -> WindowTheme {
    match theme {
        Theme::Dark => WindowTheme::Dark,
        Theme::Light => WindowTheme::Light,
    }
}

fn background(theme: Theme) -> Color {
    match theme {
        Theme::Dark => Color(0x17, 0x17, 0x17, 0xff),
        Theme::Light => Color(0xff, 0xff, 0xff, 0xff),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_window_always_has_a_way_back() {
        assert!(!closing_quits(true, false), "the tray icon opens it again");
        assert!(!closing_quits(false, true), "the Dock opens it again");
        assert!(closing_quits(false, false), "nothing would open it again");
    }

    #[test]
    fn only_the_start_at_login_is_hidden() {
        assert!(starts_hidden(["tsynapse", "--hidden"]));
        assert!(!starts_hidden(["tsynapse"]));
        assert!(!starts_hidden(["tsynapse", "--hidden=no"]));
    }
}
