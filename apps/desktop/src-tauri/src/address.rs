use url::Url;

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
