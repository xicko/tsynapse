use std::net::IpAddr;

use url::Url;

const SHARED: [u8; 2] = [100, 64];
const TAILNET: [u16; 3] = [0xfd7a, 0x115c, 0xa1e0];

#[derive(Debug, PartialEq, Eq, thiserror::Error)]
pub enum AddressError {
    #[error("this is not an address")]
    NotAnAddress,
    #[error("the address must start with http:// or https://")]
    Scheme,
    #[error("the address must not contain a user name or password")]
    Credentials,
    #[error("the address must not contain a path")]
    Path,
}

pub fn hub_address(text: &str) -> Result<String, AddressError> {
    let url = Url::parse(text).map_err(|_| AddressError::NotAnAddress)?;
    if !matches!(url.scheme(), "http" | "https") {
        return Err(AddressError::Scheme);
    }
    if !url.username().is_empty() || url.password().is_some() {
        return Err(AddressError::Credentials);
    }
    if url.path() != "/" || url.query().is_some() || url.fragment().is_some() {
        return Err(AddressError::Path);
    }
    Ok(url.origin().ascii_serialization())
}

pub fn web_page(text: &str) -> Option<Url> {
    let url = Url::parse(text).ok()?;
    let is_open = url.username().is_empty() && url.password().is_none();
    (matches!(url.scheme(), "http" | "https") && is_open).then_some(url)
}

pub fn is_in_tailnet(address: IpAddr) -> bool {
    match address.to_canonical() {
        IpAddr::V4(address) => {
            let [first, second, ..] = address.octets();
            first == SHARED[0] && second & 0xc0 == SHARED[1]
        }
        IpAddr::V6(address) => address.segments().starts_with(&TAILNET),
    }
}

#[derive(Debug, PartialEq, Eq)]
pub enum Destination {
    App,
    Browser,
    Nowhere,
}

pub fn destination(url: &Url, app: &Url) -> Destination {
    if same_origin(url, app) {
        return Destination::App;
    }
    match url.scheme() {
        "http" | "https" | "mailto" => Destination::Browser,
        "blob" if Url::parse(url.path()).is_ok_and(|maker| same_origin(&maker, app)) => {
            Destination::App
        }
        _ => Destination::Nowhere,
    }
}

pub fn is_page_of_agent(url: &Url, hub: &str) -> bool {
    let Ok(hub) = Url::parse(hub) else {
        return false;
    };
    let parts: Vec<_> = url.path().split('/').collect();
    let (["", "api", "v1", "agent-pages", id, "view" | "document"]
    | [
        "",
        "api",
        "v1",
        "agent-attachments" | "files",
        id,
        "page",
        "view" | "document",
    ]) = parts[..]
    else {
        return false;
    };
    same_origin(url, &hub)
        && !id.is_empty()
        && id
            .chars()
            .all(|character| character.is_ascii_hexdigit() || character == '-')
}

fn same_origin(one: &Url, other: &Url) -> bool {
    one.scheme() == other.scheme() && one.host() == other.host() && one.port() == other.port()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_hub_is_an_origin_and_nothing_else() {
        for (text, expected) in [
            ("http://hub.test:7420", Ok("http://hub.test:7420")),
            ("http://HUB.test:7420/", Ok("http://hub.test:7420")),
            ("https://hub.test", Ok("https://hub.test")),
            ("http://[fd7a::1]:7420", Ok("http://[fd7a::1]:7420")),
            ("hub.test", Err(AddressError::NotAnAddress)),
            ("", Err(AddressError::NotAnAddress)),
            ("file:///etc/passwd", Err(AddressError::Scheme)),
            ("ws://hub.test", Err(AddressError::Scheme)),
            ("http://me:secret@hub.test", Err(AddressError::Credentials)),
            ("http://hub.test/api", Err(AddressError::Path)),
            ("http://hub.test/?next=x", Err(AddressError::Path)),
        ] {
            assert_eq!(hub_address(text).as_deref(), expected.as_deref(), "{text}");
        }
    }

    #[test]
    fn only_the_address_of_a_web_page_reaches_the_browser() {
        for (text, expected) in [
            ("https://example.com/a?b=c#d", true),
            ("http://localhost:3000/", true),
            ("http://[fd7a:115c:a1e0::1]:7420/", true),
            ("example.com", false),
            ("https://me:secret@example.com/", false),
            ("https://example.com@evil.test/", false),
            ("file:///etc/passwd", false),
            ("javascript:alert(1)", false),
            ("smb://server.test/share", false),
            ("", false),
        ] {
            assert_eq!(web_page(text).is_some(), expected, "{text}");
        }
    }

    #[test]
    fn only_a_locked_page_of_the_own_hub_is_shown_beside_the_app() {
        let id = "019b51c4-7a7e-7c1f-8a54-0e6f0f6f1a11";
        for (address, expected) in [
            (
                format!("http://hub.test:7420/api/v1/agent-pages/{id}/view?replies=true"),
                true,
            ),
            (
                format!("http://hub.test:7420/api/v1/agent-pages/{id}/document#second"),
                true,
            ),
            (
                format!("http://hub.test/api/v1/agent-pages/{id}/view"),
                false,
            ),
            (
                format!("https://hub.test:7420/api/v1/agent-pages/{id}/view"),
                false,
            ),
            (
                format!("http://evil.test:7420/api/v1/agent-pages/{id}/view"),
                false,
            ),
            (
                format!("http://hub.test:7420@evil.test/api/v1/agent-pages/{id}/view"),
                false,
            ),
            (
                format!("http://hub.test:7420/api/v1/files/{id}/page/view?replies=true"),
                true,
            ),
            (
                format!("http://hub.test:7420/api/v1/agent-attachments/{id}/page/document"),
                true,
            ),
            (
                format!("http://hub.test:7420/api/v1/files/{id}/view"),
                false,
            ),
            (
                format!("http://hub.test:7420/api/v1/files/{id}/page/content"),
                false,
            ),
            (
                format!("http://hub.test:7420/api/v1/agent-attachments/{id}/content"),
                false,
            ),
            (
                format!("http://hub.test:7420/api/v1/agent-pages/{id}/view/more"),
                false,
            ),
            (
                format!("http://hub.test:7420/api/v1/agent-pages/{id}"),
                false,
            ),
            (
                "http://hub.test:7420/api/v1/agent-pages//view".into(),
                false,
            ),
            (
                "http://hub.test:7420/api/v1/agent-pages/..%2f..%2fx/view".into(),
                false,
            ),
            ("http://hub.test:7420/".into(), false),
        ] {
            let link = Url::parse(&address).unwrap();
            assert_eq!(
                is_page_of_agent(&link, "http://hub.test:7420"),
                expected,
                "{address}"
            );
        }
        let link = Url::parse(&format!("http://hub.test/api/v1/agent-pages/{id}/view")).unwrap();
        assert!(
            !is_page_of_agent(&link, ""),
            "without a hub there is no page of it"
        );
    }

    #[test]
    fn only_the_app_itself_opens_in_the_window() {
        for origin in ["tauri://localhost", "http://tauri.localhost"] {
            let app = Url::parse(origin).unwrap();
            for (link, expected) in [
                (app.join("/settings").unwrap().as_str(), Destination::App),
                (format!("blob:{origin}/0d3f").as_str(), Destination::App),
                ("blob:https://example.com/0d3f", Destination::Nowhere),
                ("https://example.com/a", Destination::Browser),
                ("http://hub.test:7420/", Destination::Browser),
                ("http://localhost/", Destination::Browser),
                ("mailto:me@example.com", Destination::Browser),
                ("file:///etc/passwd", Destination::Nowhere),
                ("javascript:alert(1)", Destination::Nowhere),
                ("smb://server.test/share", Destination::Nowhere),
                ("tauri://other/", Destination::Nowhere),
            ] {
                let link = Url::parse(link).unwrap();
                assert_eq!(destination(&link, &app), expected, "{link} from {app}");
            }
        }
    }
}
