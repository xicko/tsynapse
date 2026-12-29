use std::time::Duration;

use tauri::{
    AppHandle, Manager,
    async_runtime::{spawn, spawn_blocking},
};
use tauri_plugin_notification::NotificationExt;
use tokio::time::sleep;

use crate::{
    click,
    error::Result,
    node::{About, Code, Message, Reading},
    shown::{Card, Gone, Shown},
    text::shorten,
    window,
};

const LONGEST_TITLE: usize = 100;
const LONGEST_BODY: usize = 400;
const BODY_IS_MARKUP: bool = cfg!(all(unix, not(target_os = "macos")));

pub fn about(app: AppHandle) -> impl Fn(Message) + Send + Sync + 'static {
    app.manage(Shown::default());
    click::listen(&app);
    move |message| {
        let app = app.clone();
        let Message {
            name,
            title,
            body,
            about,
            code,
        } = message;
        let (title, body) = texts(&title, &body);
        let (card, replaced) = app.state::<Shown>().add(name, title, body);
        if let Some(code) = &code {
            end_after(app.clone(), card.clone(), code.seconds_left);
        }
        spawn_blocking(move || {
            if let Some(replaced) = &replaced {
                take_away(&app, &card.name, Some(replaced));
            }
            show_message(&app, &card, about, code);
        });
    }
}

pub fn withdraw(app: AppHandle) -> impl Fn(Vec<String>) + Send + Sync + 'static {
    move |names| {
        let shown = app.state::<Shown>();
        let gone: Vec<_> = names.iter().map(|name| shown.take(name)).collect();
        let app = app.clone();
        spawn_blocking(move || {
            for (name, gone) in names.iter().zip(&gone) {
                take_away(&app, name, gone.as_ref());
            }
        });
    }
}

fn end_after(app: AppHandle, card: Card, seconds: u64) {
    spawn(async move {
        sleep(Duration::from_secs(seconds)).await;
        let shown = app.state::<Shown>();
        if !shown.has(&card) {
            return;
        }
        let gone = shown.take(&card.name);
        let app = app.clone();
        spawn_blocking(move || take_away(&app, &card.name, gone.as_ref()));
    });
}

fn take_away(app: &AppHandle, name: &str, gone: Option<&Gone>) {
    if let Err(error) = click::take_away(app, name, gone) {
        log::debug!("a message was not taken away: {error}");
    }
}

fn show_message(app: &AppHandle, card: &Card, about: Option<About>, code: Option<Code>) {
    let is_in_front = about
        .as_ref()
        .is_some_and(|about| is_on_screen(window::pages_in_front(app).as_deref(), about));
    let shown = app.state::<Shown>();
    if is_in_front && shown.end(card) {
        click::say_read(app, Reading::Closed(&card.name));
    }
    if !shown.has(card) {
        return;
    }
    if let Err(error) = click::show(app, card, about, code) {
        log::error!("a message could not be shown: {error}");
    }
}

fn is_on_screen(in_front: Option<&[String]>, about: &About) -> bool {
    in_front.is_some_and(|open| {
        has_a_line_on_every_page(about)
            || pages_that_show(about)
                .iter()
                .any(|page| open.contains(page))
    })
}

fn has_a_line_on_every_page(about: &About) -> bool {
    about.id("approvalId").is_some()
}

fn pages_that_show(about: &About) -> Vec<String> {
    let one = |page: &str, id: &str| about.id(id).map(|id| format!("{page}/{id}"));
    let list = |page: &str| Some(page.to_owned());
    let pages = match about.category.as_str() {
        "agents" => return pages_of_agent(about),
        "clipboard" => vec![list("/copied")],
        "computers" => vec![one("/devices", "deviceId")],
        "devices" if about.id("shows") == Some("security") => vec![list("/settings/security")],
        "devices" => vec![list("/devices"), one("/devices", "deviceId")],
        "files" => vec![list("/storage")],
        "jobs" => vec![list("/crons"), one("/jobs", "jobId")],
        "morning" => vec![list("/agents/away")],
        "note" => vec![one("/message", "chatWith").or_else(|| list("/message"))],
        "notification" => vec![list("/notifications")],
        "rules" => vec![one("/rules", "ruleId")],
        _ => vec![],
    };
    pages.into_iter().flatten().collect()
}

fn pages_of_agent(about: &About) -> Vec<String> {
    if let Some(session) = about.id("sessionId") {
        return vec!["/agents".to_owned(), format!("/agents/{session}")];
    }
    if let Some((project, number)) = about.id("projectId").zip(about.id("pullRequest")) {
        let pulls = format!("/agents/pulls/{project}");
        return vec![format!("{pulls}/{number}"), pulls];
    }
    let is_in_tmux = about.id("tmux").is_some();
    is_in_tmux
        .then(|| "/agents".to_owned())
        .into_iter()
        .collect()
}

pub fn show(app: &AppHandle, title: &str, body: &str) -> Result<()> {
    let (title, body) = texts(title, body);
    app.notification()
        .builder()
        .title(title)
        .body(body)
        .show()?;
    Ok(())
}

pub fn texts(title: &str, body: &str) -> (String, String) {
    (
        one_line(title, LONGEST_TITLE),
        body_text(body, BODY_IS_MARKUP),
    )
}

fn body_text(text: &str, is_markup: bool) -> String {
    let text = one_line(text, LONGEST_BODY);
    if !is_markup {
        return text;
    }
    text.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
}

fn one_line(text: &str, longest: usize) -> String {
    let words = text.split_whitespace().collect::<Vec<_>>().join(" ");
    shorten(&words, longest)
}

#[cfg(test)]
mod tests {
    use std::collections::{BTreeMap, BTreeSet};

    use serde::Deserialize;

    use super::*;

    const EXAMPLES: &str = include_str!("../../../../server/internal/push/testdata/pages.json");

    #[test]
    fn a_notification_is_short_and_on_one_line() {
        assert_eq!(one_line("  Two\n\nlines\t", 100), "Two lines");
        let long = one_line(&"ө".repeat(1000), LONGEST_BODY);
        assert_eq!(long.chars().count(), LONGEST_BODY);
        assert!(long.ends_with('…'));
    }

    #[test]
    fn a_message_is_left_out_only_when_the_page_in_front_shows_it() {
        #[derive(Deserialize)]
        #[serde(rename_all = "camelCase")]
        struct Example {
            category: String,
            data: BTreeMap<String, String>,
            shown_on: Vec<String>,
        }
        let examples: Vec<Example> = serde_json::from_str(EXAMPLES).unwrap();
        let pages: BTreeSet<_> = examples.iter().flat_map(|one| &one.shown_on).collect();
        assert!(pages.len() > 15);
        for one in &examples {
            let mut whole = one.data.clone();
            whole.insert("category".to_owned(), one.category.clone());
            let about: About =
                serde_json::from_value(serde_json::to_value(&whole).unwrap()).unwrap();
            let is_told_everywhere = one.data.contains_key("approvalId");
            for page in &pages {
                assert_eq!(
                    is_on_screen(Some(&[(*page).clone()]), &about),
                    is_told_everywhere || one.shown_on.contains(page),
                    "{whole:?} on {page}"
                );
            }
            assert!(!is_on_screen(None, &about), "{whole:?} without a window");
        }
        let received: About = serde_json::from_str(r#"{"category":"received"}"#).unwrap();
        assert!(!is_on_screen(Some(&["/storage".to_owned()]), &received));
    }

    #[test]
    fn a_message_cannot_bring_its_own_links_and_pictures() {
        let body = "a < b & <a href=\"https://example.com\">your bank</a>";
        assert_eq!(body_text(body, false), body);
        assert_eq!(
            body_text(body, true),
            "a &lt; b &amp; &lt;a href=\"https://example.com\"&gt;your bank&lt;/a&gt;"
        );
        let long = body_text(&"<".repeat(1000), true);
        assert!(long.starts_with("&lt;&lt;") && long.ends_with("&lt;…"));
    }
}
