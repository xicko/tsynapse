use std::sync::Arc;

use tauri::{AppHandle, Manager, WebviewWindow, WebviewWindowBuilder, webview::NewWindowResponse};

use super::{LABEL, system};
use crate::{
    address::{Destination, destination},
    desktop::Desktop,
    error::Result,
    page::Stage,
    stage::{is_gone_soon, may_leave},
    window::{config, fixed, leave_to_the_browser, may_have, page_address, set_theme},
};

pub struct PanelWindow {
    app: AppHandle,
    desktop: Arc<Desktop>,
}

impl PanelWindow {
    pub fn new(app: AppHandle, desktop: Arc<Desktop>) -> Self {
        Self { app, desktop }
    }

    fn window(&self) -> Option<WebviewWindow> {
        self.app.get_webview_window(LABEL)
    }

    async fn create(&self) -> Result<WebviewWindow> {
        let page = page_address(&self.app)?;
        let theme = self.desktop.settings().theme;
        let config = config(&self.app, LABEL)?;
        let opening = (self.app.clone(), page.clone());
        let builder = WebviewWindowBuilder::from_config(&self.app, &config)?;
        let window = system::shape(builder)
            .theme(fixed(theme))
            .on_navigation(move |url| destination(url, &page) == Destination::App)
            .on_new_window(move |url, _| {
                leave_to_the_browser(&opening.0, &url, &opening.1);
                NewWindowResponse::Deny
            })
            .on_permission_request(|_, kind| may_have(kind))
            .build()?;
        set_theme(&window, theme)?;
        #[cfg(target_os = "linux")]
        crate::dead_page::load_again(&window)?;
        system::prepare(&window).await?;
        Ok(window)
    }

    async fn open(&self) -> Result<()> {
        let window = match self.window() {
            Some(window) => window,
            None => self.create().await?,
        };
        let size = window
            .inner_size()?
            .to_logical::<f64>(window.scale_factor()?);
        system::move_beside_the_icon(&window, size).await?;
        system::bring_forward(&window).await
    }

    async fn leave(&self, window: WebviewWindow) -> Result<()> {
        system::let_go(&window).await?;
        #[cfg(target_os = "linux")]
        crate::dead_page::end(&self.app, LABEL);
        window.destroy()?;
        Ok(())
    }
}

impl Stage for PanelWindow {
    async fn show(&self) {
        if let Err(error) = self.open().await {
            log::error!("the panel could not be shown: {error}");
        }
    }

    async fn hide(&self) -> bool {
        let Some(window) = self.window() else {
            return false;
        };
        if let Err(error) = window.hide() {
            log::error!("the panel could not be hidden: {error}");
            return false;
        }
        true
    }

    async fn would_lose_something(&self) -> bool {
        match self.window() {
            Some(window) => !may_leave(&window).await,
            None => false,
        }
    }

    async fn close(&self) {
        let Some(window) = self.window() else {
            return;
        };
        self.desktop.forget_page(LABEL);
        if let Err(error) = self.leave(window).await {
            log::error!("the panel could not be closed: {error}");
            return;
        }
        is_gone_soon(&self.app, LABEL).await;
    }
}
