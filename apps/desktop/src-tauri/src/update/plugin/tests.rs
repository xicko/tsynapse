use std::{
    io::{BufRead, BufReader, Cursor, Write},
    net::{TcpListener, TcpStream},
    sync::Mutex,
    thread,
};

use base64::{Engine, engine::general_purpose::STANDARD};
use minisign::{KeyAlgorithm, KeyPair, PublicKeyBox, SecretKey};
use serde_json::{Value, json};
use tauri::{
    App,
    async_runtime::block_on,
    test::{MockRuntime, mock_builder, mock_context, noop_assets},
};

use super::*;

const FILE: &str = "/api/v1/programs/tsynapse-darwin-arm64.app.tar.gz";
const RELEASE: &str = "2026-12-24-ba9876543210";

fn encode(text: &str) -> String {
    STANDARD.encode(text)
}

fn key() -> (String, SecretKey) {
    let KeyPair { pk, sk } = KeyPair::generate_unencrypted_keypair(KeyAlgorithm::Ed25519).unwrap();
    let public: PublicKeyBox = pk.to_box().unwrap();
    (encode(&public.to_string()), sk)
}

fn sign(key: &SecretKey, content: &[u8], version: &str) -> String {
    let comment = format!("timestamp:1798000000\tfile:tsynapse.app.tar.gz\tversion:{version}");
    let signature = minisign::sign(None, key, Cursor::new(content), Some(&comment), None);
    encode(&signature.unwrap().to_string())
}

struct Hub {
    address: String,
    asked: Arc<Mutex<Vec<String>>>,
}

impl Hub {
    fn new(answer: impl Fn(&str) -> (u16, Vec<u8>) + Send + 'static) -> Self {
        let listener = TcpListener::bind("127.0.0.1:0").unwrap();
        let address = format!("http://{}", listener.local_addr().unwrap());
        let asked = Arc::new(Mutex::new(Vec::new()));
        let heard = Arc::clone(&asked);
        thread::spawn(move || {
            for stream in listener.incoming().flatten() {
                let path = path_asked_in(&stream);
                let (status, content) = answer(&path);
                heard.lock().unwrap().push(path);
                reply(stream, status, &content);
            }
        });
        Self { address, asked }
    }

    fn with(release: Value, file: Vec<u8>) -> Self {
        Self::new(move |path| {
            if path == FILE {
                (200, file.clone())
            } else {
                (200, serde_json::to_vec(&release).unwrap())
            }
        })
    }
}

fn path_asked_in(stream: &TcpStream) -> String {
    let mut lines = BufReader::new(stream).lines();
    let first = lines.next().unwrap().unwrap();
    for line in lines {
        if line.unwrap().is_empty() {
            break;
        }
    }
    first.split(' ').nth(1).unwrap().to_owned()
}

fn reply(mut stream: TcpStream, status: u16, content: &[u8]) {
    let length = content.len();
    let head =
        format!("HTTP/1.1 {status} X\r\nContent-Length: {length}\r\nConnection: close\r\n\r\n");
    let _ = stream.write_all(head.as_bytes());
    let _ = stream.write_all(content);
}

fn app(public_key: &str) -> App<MockRuntime> {
    let mut context = mock_context(noop_assets());
    context.package_info_mut().version = "1.0.0".parse().unwrap();
    context.config_mut().plugins.0.insert(
        "updater".into(),
        json!({
            "pubkey": public_key,
            "endpoints": [],
            "dangerousInsecureTransportProtocol": true,
            "requireSignedVersion": true,
        }),
    );
    mock_builder()
        .plugin(tauri_plugin_updater::Builder::new().build())
        .build(context)
        .unwrap()
}

fn release(version: &str, signature: &str) -> Value {
    json!({
        "version": version,
        "url": format!("http://192.0.2.1:9{FILE}"),
        "signature": signature,
        "pub_date": "2026-12-24T03:04:05Z",
        "notes": RELEASE,
    })
}

fn look_at(app: &App<MockRuntime>, hub: &str) -> Result<Option<Update>> {
    block_on(look(app.handle(), hub, "app", || {}))
}

fn fetch(app: &App<MockRuntime>, hub: &Hub, largest: usize) -> Result<Vec<u8>> {
    let update = look_at(app, &hub.address).unwrap().unwrap();
    block_on(download(&update, largest, |_, _| {}))
}

#[test]
fn a_signed_release_comes_from_the_hub_whatever_address_it_names() {
    let (public, secret) = key();
    let content = b"the next version".to_vec();
    let signature = sign(&secret, &content, "1.357.10");
    let hub = Hub::with(release("1.357.10", &signature), content.clone());
    let app = app(&public);
    let update = look_at(&app, &hub.address).unwrap().unwrap();
    assert_eq!(name(&update), RELEASE);
    assert_eq!(fetch(&app, &hub, LARGEST_FILE).unwrap(), content);
    let asked = hub.asked.lock().unwrap().clone();
    assert!(asked[0].starts_with("/api/v1/desktop-updates/"));
    assert_eq!(asked.last().unwrap(), FILE);
}

#[test]
fn a_file_with_a_wrong_signature_is_refused() {
    let (public, secret) = key();
    let (_, stranger) = key();
    let content = b"the next version".to_vec();
    let app = app(&public);
    for (signature, sent) in [
        (sign(&stranger, &content, "2.0.0"), content.clone()),
        (sign(&secret, &content, "2.0.0"), b"something else".to_vec()),
        (sign(&secret, &content, "1.5.0"), content.clone()),
        ("nonsense".to_owned(), content.clone()),
        (String::new(), content.clone()),
    ] {
        let hub = Hub::with(release("2.0.0", &signature), sent);
        let refused = fetch(&app, &hub, LARGEST_FILE);
        assert!(matches!(refused, Err(Error::Untrusted)), "{refused:?}");
    }
}

#[test]
fn an_older_hub_a_release_without_this_app_and_the_same_version_are_nothing_new() {
    let app = app(&key().0);
    for hub in [
        Hub::new(|_| (404, Vec::new())),
        Hub::new(|_| (204, Vec::new())),
        Hub::with(release("1.0.0", "x"), Vec::new()),
        Hub::with(release("0.9.0", "x"), Vec::new()),
    ] {
        assert!(look_at(&app, &hub.address).unwrap().is_none());
    }
}

#[test]
fn a_hub_outside_the_tailnet_is_not_asked_over_plain_http() {
    let app = app(&key().0);
    let refused = look_at(&app, "http://192.0.2.1:7420");
    assert!(matches!(refused, Err(Error::HubOutside)));
}

#[test]
fn a_hub_that_is_away_is_told_as_that() {
    let closed = TcpListener::bind("127.0.0.1:0").unwrap();
    let address = format!("http://{}", closed.local_addr().unwrap());
    drop(closed);
    let away = look_at(&app(&key().0), &address);
    assert!(matches!(away, Err(Error::HubSilent)));
}

#[test]
fn an_update_comes_from_another_address_when_the_usual_one_is_silent() {
    let (public, secret) = key();
    let content = b"the next version".to_vec();
    let signature = sign(&secret, &content, "2.0.0");
    let hub = Hub::with(release("2.0.0", &signature), content.clone());
    let app = app(&public);
    let silent = TcpListener::bind("127.0.0.1:0").unwrap();
    let usual = format!("http://{}", silent.local_addr().unwrap());
    let looks = look_at_each(app.handle(), vec![usual, hub.address.clone()], "app", || {});
    let update = block_on(looks).unwrap().unwrap();
    assert_eq!(
        update.download_url.as_str(),
        format!("{}{FILE}", hub.address)
    );
    let fetched = block_on(download(&update, LARGEST_FILE, |_, _| {}));
    assert_eq!(fetched.unwrap(), content);
}

#[test]
fn nobody_asks_another_address_while_the_usual_one_answers() {
    let app = app(&key().0);
    let usual = Hub::new(|_| (204, Vec::new()));
    let other = Hub::with(release("2.0.0", "x"), Vec::new());
    let addresses = vec![usual.address, other.address];
    let found = block_on(look_at_each(app.handle(), addresses, "app", || {}));
    assert!(found.unwrap().is_none());
    assert!(other.asked.lock().unwrap().is_empty());
}

#[test]
fn another_address_outside_the_tailnet_is_not_asked_either() {
    let app = app(&key().0);
    let addresses = vec![
        "http://192.0.2.1:7420".into(),
        "http://192.0.2.2:7420".into(),
    ];
    let refused = block_on(look_at_each(app.handle(), addresses, "app", || {}));
    assert!(matches!(refused, Err(Error::HubOutside)));
}

#[test]
fn a_file_without_an_end_is_not_taken_into_memory() {
    let (public, secret) = key();
    let content = vec![7; 4 << 20];
    let hub = Hub::with(release("2.0.0", &sign(&secret, &content, "2.0.0")), content);
    let refused = fetch(&app(&public), &hub, 1 << 20).map(|content| content.len());
    assert!(matches!(refused, Err(Error::TooLarge)), "{refused:?}");
}

#[test]
fn the_part_that_arrived_is_a_percentage() {
    assert_eq!(percent_of(25, Some(100)), 25);
    assert_eq!(percent_of(101, Some(100)), 100);
    assert_eq!(percent_of(5, None), 100);
}
