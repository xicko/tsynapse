use std::{fs, io, net::SocketAddr, path::Path, time::Duration};

use futures_util::{SinkExt, StreamExt};
use hmac::{Hmac, KeyInit, Mac};
use serde::{Deserialize, Serialize};
use sha2::Sha256;
use tokio::{net::TcpStream, time::timeout};
use tokio_tungstenite::{
    WebSocketStream, client_async,
    tungstenite::{self, Message},
};
use url::Url;

const FILE: &str = "node.bell";
const PATIENCE: Duration = Duration::from_secs(5);
const OF_THE_NODE: &str = "node";
const OF_THE_APP: &str = "app";

pub type Socket = WebSocketStream<TcpStream>;

#[derive(Debug, thiserror::Error)]
pub enum Missed {
    #[error("no node of this computer takes its cameras")]
    Nobody,
    #[error("the node does not prove that it is the one of this account")]
    Stranger,
    #[error("the node did not answer in time")]
    Silent,
    #[error(transparent)]
    Io(#[from] io::Error),
    #[error(transparent)]
    Json(#[from] serde_json::Error),
    #[error(transparent)]
    Random(#[from] getrandom::Error),
    #[error(transparent)]
    Socket(#[from] tungstenite::Error),
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct Bell {
    #[serde(default)]
    cameras: String,
    #[serde(default)]
    cameras_key: String,
}

#[derive(Serialize)]
struct Challenge<'a> {
    challenge: &'a str,
}

#[derive(Deserialize)]
struct Answer {
    challenge: String,
    proof: String,
}

#[derive(Serialize)]
struct Proof {
    proof: String,
}

struct Meeting<'a> {
    key: &'a str,
    place: &'a str,
    of_the_app: &'a str,
    of_the_node: &'a str,
}

impl Meeting<'_> {
    fn sealed(&self, by: &str) -> Option<Hmac<Sha256>> {
        let mut seal = Hmac::<Sha256>::new_from_slice(self.key.as_bytes()).ok()?;
        let lines = [by, self.place, self.of_the_app, self.of_the_node];
        seal.update(lines.join("\n").as_bytes());
        Some(seal)
    }

    fn proof(&self, by: &str) -> Option<String> {
        Some(hex::encode(self.sealed(by)?.finalize().into_bytes()))
    }

    fn is_proved(&self, by: &str, proof: &str) -> bool {
        let seal = self.sealed(by).zip(hex::decode(proof).ok());
        seal.is_some_and(|(seal, proof)| seal.verify_slice(&proof).is_ok())
    }
}

pub async fn ring(folder: &Path) -> Result<Socket, Missed> {
    let bell: Bell = match fs::read(folder.join(FILE)) {
        Ok(content) => serde_json::from_slice(&content)?,
        Err(error) if error.kind() == io::ErrorKind::NotFound => return Err(Missed::Nobody),
        Err(error) => return Err(error.into()),
    };
    if bell.cameras_key.is_empty() {
        return Err(Missed::Nobody);
    }
    let place = place_of(&bell.cameras).ok_or(Missed::Nobody)?;
    timeout(PATIENCE, meet(&bell, place))
        .await
        .map_err(|_| Missed::Silent)?
}

fn place_of(address: &str) -> Option<SocketAddr> {
    let address = Url::parse(address).ok()?;
    let host = address.host_str()?;
    let place: SocketAddr = format!("{host}:{}", address.port()?).parse().ok()?;
    (address.scheme() == "ws" && place.ip().is_loopback()).then_some(place)
}

async fn meet(bell: &Bell, place: SocketAddr) -> Result<Socket, Missed> {
    let stream = TcpStream::connect(place).await?;
    let (mut socket, _) = client_async(&bell.cameras, stream).await?;
    let mut random = [0; 32];
    getrandom::fill(&mut random)?;
    let own = hex::encode(random);
    let question = serde_json::to_string(&Challenge { challenge: &own })?;
    socket.send(Message::text(question)).await?;
    let Some(Message::Text(answer)) = socket.next().await.transpose()? else {
        return Err(Missed::Stranger);
    };
    let answer: Answer = serde_json::from_str(&answer)?;
    let meeting = Meeting {
        key: &bell.cameras_key,
        place: &place.to_string(),
        of_the_app: &own,
        of_the_node: &answer.challenge,
    };
    if !meeting.is_proved(OF_THE_NODE, &answer.proof) {
        return Err(Missed::Stranger);
    }
    let proof = meeting.proof(OF_THE_APP).ok_or(Missed::Stranger)?;
    let proof = serde_json::to_string(&Proof { proof })?;
    socket.send(Message::text(proof)).await?;
    Ok(socket)
}

#[cfg(test)]
pub mod testing {
    use tokio::net::TcpListener;
    use tokio_tungstenite::accept_async;

    use super::*;

    pub const KEY: &str = "only this account can read it";

    pub async fn hang(folder: &Path) -> TcpListener {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let place = listener.local_addr().unwrap();
        let bell = format!(r#"{{"cameras":"ws://{place}/cameras","camerasKey":"{KEY}"}}"#);
        fs::write(folder.join(FILE), bell).unwrap();
        listener
    }

    pub async fn answer(listener: &TcpListener, key: &str) -> (Socket, bool) {
        let (stream, _) = listener.accept().await.unwrap();
        let mut socket = accept_async(stream).await.unwrap();
        let said = |message: Message, name: &str| {
            let said: serde_json::Value = serde_json::from_slice(&message.into_data()).unwrap();
            said[name].as_str().unwrap().to_owned()
        };
        let asked = said(socket.next().await.unwrap().unwrap(), "challenge");
        let meeting = Meeting {
            key,
            place: &listener.local_addr().unwrap().to_string(),
            of_the_app: &asked,
            of_the_node: "of the node",
        };
        let proof = meeting.proof(OF_THE_NODE).unwrap();
        let line = format!(r#"{{"challenge":"of the node","proof":"{proof}"}}"#);
        socket.send(Message::text(line)).await.unwrap();
        let is_proved = match socket.next().await {
            Some(Ok(message @ Message::Text(_))) => {
                meeting.is_proved(OF_THE_APP, &said(message, "proof"))
            }
            _ => false,
        };
        (socket, is_proved)
    }
}

#[cfg(test)]
mod tests {
    use tempfile::tempdir;

    use super::{testing::*, *};

    #[test]
    fn a_proof_is_the_one_that_the_node_makes() {
        let (of_the_app, of_the_node) = ("a".repeat(64), "b".repeat(64));
        let meeting = Meeting {
            key: "key",
            place: "127.0.0.1:49213",
            of_the_app: &of_the_app,
            of_the_node: &of_the_node,
        };
        let node = "57199e5fbcc7312efbb7bd55286a4f8efadc2f5ff0a150d4ef9cb28c24e0e7eb";
        let app = "2ab8438bba5d4114fcaccb8707da184f37a22e115ee875a908deeb5580b595fb";
        assert_eq!(meeting.proof(OF_THE_NODE).as_deref(), Some(node));
        assert_eq!(meeting.proof(OF_THE_APP).as_deref(), Some(app));
        assert!(meeting.is_proved(OF_THE_NODE, node));
        for wrong in [app, "", "57", "not hex"] {
            assert!(!meeting.is_proved(OF_THE_NODE, wrong), "{wrong}");
        }
    }

    #[tokio::test]
    async fn the_node_and_the_app_prove_themselves() {
        let folder = tempdir().unwrap();
        let node = hang(folder.path()).await;
        let (met, (_socket, is_proved)) = tokio::join!(ring(folder.path()), answer(&node, KEY));
        assert!(met.is_ok() && is_proved);
    }

    #[tokio::test]
    async fn a_stranger_at_the_port_hears_nothing_more() {
        let folder = tempdir().unwrap();
        let node = hang(folder.path()).await;
        let (met, (_socket, is_proved)) =
            tokio::join!(ring(folder.path()), answer(&node, "another key"));
        assert!(matches!(met, Err(Missed::Stranger)) && !is_proved);
    }

    #[test]
    fn only_a_node_of_this_computer_is_asked() {
        assert!(place_of("ws://127.0.0.1:49213/cameras").is_some());
        for elsewhere in [
            "",
            "ws://100.64.0.2:49213/cameras",
            "ws://node.test:49213/cameras",
            "http://127.0.0.1:49213/cameras",
            "ws://127.0.0.1/cameras",
        ] {
            assert_eq!(place_of(elsewhere), None, "{elsewhere}");
        }
    }
}
