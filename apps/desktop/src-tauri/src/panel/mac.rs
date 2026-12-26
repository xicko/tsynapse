use objc2_app_kit::{NSWindowButton, NSWindowStyleMask};
use tauri::{
    AppHandle, Manager, TitleBarStyle, Webview, WebviewWindow, WebviewWindowBuilder, Wry,
};
use tauri_nspanel::{CollectionBehavior, ManagerExt, PanelLevel, WebviewWindowExt, tauri_panel};
use tokio::sync::oneshot;

use super::LABEL;
use crate::error;

tauri_panel! {
    panel!(ClipboardPanel {
        config: {
            can_become_key_window: true,
            is_floating_panel: true
        }
    })
}

pub fn shape(
    builder: WebviewWindowBuilder<'_, Wry, AppHandle>,
) -> WebviewWindowBuilder<'_, Wry, AppHandle> {
    builder
        .decorations(true)
        .title_bar_style(TitleBarStyle::Overlay)
        .hidden_title(true)
        .focused(false)
}

pub async fn prepare(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        let panel = window.to_panel::<ClipboardPanel<Wry>>()?;
        panel
            .add_style_mask(NSWindowStyleMask::NonactivatingPanel)
            .map_err(std::io::Error::other)
            .map_err(tauri::Error::Io)?;
        panel.set_level(PanelLevel::Status.value());
        panel.set_hides_on_deactivate(false);
        panel.set_collection_behavior(
            CollectionBehavior::new()
                .move_to_active_space()
                .full_screen_auxiliary()
                .value(),
        );
        panel.as_panel().setCanHide(false);
        let buttons = [
            NSWindowButton::CloseButton,
            NSWindowButton::MiniaturizeButton,
            NSWindowButton::ZoomButton,
        ];
        for button in buttons {
            if let Some(button) = panel.as_panel().standardWindowButton(button) {
                button.setHidden(true);
            }
        }
        Ok(())
    })
    .await
}

pub async fn bring_forward(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        if let Ok(panel) = window.app_handle().get_webview_panel(LABEL) {
            panel.show_and_make_key();
            let page: &Webview = window.as_ref();
            page.set_focus()?;
        }
        Ok(())
    })
    .await
}

pub async fn let_go(window: &WebviewWindow) -> error::Result<()> {
    on_the_main_thread(window, |window| {
        if let Ok(panel) = window.app_handle().get_webview_panel(LABEL) {
            panel.to_window();
        }
        Ok(())
    })
    .await
}

async fn on_the_main_thread(
    window: &WebviewWindow,
    work: impl FnOnce(&WebviewWindow) -> tauri::Result<()> + Send + 'static,
) -> error::Result<()> {
    let (sender, done) = oneshot::channel();
    let owned = window.clone();
    window.run_on_main_thread(move || {
        let _ = sender.send(work(&owned));
    })?;
    match done.await {
        Ok(result) => Ok(result?),
        Err(_) => Err(tauri::Error::FailedToReceiveMessage.into()),
    }
}
