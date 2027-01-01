# The camera of a computer

The owner looks at the camera of a computer from any of their devices, live. There is no sound, nothing is recorded, and agents have no tool for it. What keeps it private is in [security.md](../security.md#the-camera-of-a-computer). The reasons are in [devices.md](../decisions/devices.md#the-camera-of-a-computer) of the decisions.

```
camera                          node                               hub                      app
Linux: V4L2        -------->    node/camera  -- camera.watch -->   cameras  -- socket -->   viewer
macOS, Windows: desktop app  -- loopback -->
```

- **On Linux the node reads the camera itself,** with V4L2. It offers cameras that give MJPEG, YUYV or NV12. A laptop camera that gives only raw data, such as the Intel IPU6, needs libcamera and is left out of the list.
- **On macOS and Windows the desktop app gives the pictures to the node.** An app has the permission for the camera there, and can show a message to the person in front of it. Without the running app the computer has no camera.
- **Each picture is a JPEG of its own.** One from the camera passes through unchanged when its size fits. The node makes any other one smaller and encodes it again.
- **The camera is opened once for up to 3 viewers,** with the smallest size that is enough for all of them. It is opened again only when somebody needs a larger one.
- **A slow connection gets fewer pictures, never old ones.** The app acknowledges what it received. The node holds back a picture while too many bytes are on their way, and tells the viewer `skipped` once.
- **A camera has a lasting name:** the one in `/dev/v4l/by-id`, or the one of its plug when two cameras have the same. The name `video0` changes after a restart.

## When a view ends

| Word | Why |
| --- | --- |
| `in-use` | another program uses the camera. Linux gives it to one program at a time, and the node never takes it away |
| `unplugged` | the camera is gone |
| `not-allowed` | the system does not let tsynapse use the camera |
| `nobody-there` | the message about the viewer cannot be shown, because nobody is logged in or another account is in front |
| `app-closed` | the desktop app is not running on macOS or Windows |
| `stopped-there` | somebody ended it at the computer |
| `too-many` | 3 devices already look |
| `left` | no device watched for 20 seconds |
| `time-over` | an hour has passed |
| `other` | everything else, such as a camera that gives no picture for 10 seconds |

Before a view begins, `POST /camera-views` answers 409 with the word in its `type`, such as `urn:tsynapse:camera:in-use`. Later the socket closes with 4004 and the word as its reason. It closes with 4001 when the same device opened the view again elsewhere.

## Between the desktop app and the node

The node writes two values to `node.bell` in its folder, which only its account can read: `cameras`, the address such as `ws://127.0.0.1:49213/cameras`, and `camerasKey`, a secret that is new after each start of the node. The app reads the file again before each attempt, and connects there with a WebSocket without `Origin` and without `Authorization`. (`TestOnlyWhoReadsTheTokenHearsWhatTheNodeDoes`, `TestTheAppFindsWhereItsCamerasGo`)

**Both prove that they know the key, and nobody sends it.** Otherwise another account could wait on the port of a node that has ended, and receive the pictures. The first three messages are:

| From | Message | Meaning |
| --- | --- | --- |
| app | `{"challenge":"…"}` | 32 random bytes in hex, new for each connection |
| node | `{"challenge":"…","proof":"…"}` | its own 32 random bytes, and its proof |
| app | `{"proof":"…"}` | its proof, sent only after the one of the node is right |

A proof is HMAC-SHA256 in lower-case hex. Its key is the text of `camerasKey` as UTF-8. Its message has four lines, joined with `\n` and without one at the end: the word `node` or `app` for who proves it, the host and port that the app connected to, such as `127.0.0.1:49213`, the challenge of the app, and the challenge of the node. Both sides compare in constant time. The port is in it, so nobody can pass the messages on to the node at another port.

- **The app closes the connection when the proof of the node is wrong or missing,** and sends nothing else before it, no list and no name of a camera.
- **The node closes with 4003** when the proof of the app is wrong, or when the three messages take longer than 5 seconds. It closes with 1009 when one of them is over 1 KB. The app treats every end before its own proof was accepted as a refusal, whatever the code is.

After that the newest connection counts.

**The node offers the capability `camera` as long as the app gives it a list,** also when its settings do not name it, so the switch in the app is enough beside an installed node. The settings stay as they are, and no other capability is disturbed. When the switch goes off, the app ends or another connection takes its place without a list, the capability goes away, and a view ends with `app-closed`. The app connects only to a node of the hub that its owner said yes for, and a device still has to allow the camera on that hub. It is asked for once, and a later reconnect needs no new yes. (`TestTheCameraIsOfferedAsLongAsTheAppGivesIt`, `a_camera_is_given_only_to_a_node_of_the_hub_that_was_agreed_to`)

Text messages are JSON:

| From | Message | Meaning |
| --- | --- | --- |
| app | `{"cameras":[{"id","name","isPhone"}],"lacks":"not-allowed"}` | the list, first and after each change. `lacks` only when the system refuses |
| node | `{"show":{"number","lookers":[{"login","device"}]}}` | show the message with these viewers, in place of the last one. Without viewers, take it away |
| app | `{"shown":number}` or `{"notShown":number}` | whether the person can see it. `notShown` also later, when it is not visible any more |
| app | `{"stop":true}` | somebody pressed the button of the message |
| node | `{"open":{"number","cameraId","longestSide","framesPerSecond"}}` | open a camera. A smaller or larger picture is fine |
| app | `{"opened":number}` or `{"ended":{"number","why"}}` | it is open, or it ended with `in-use`, `unplugged`, `not-allowed` or `other` |
| node | `{"close":number}` | close this camera |

**The app opens a camera only while its own message is visible.** It does not rely on the node for this:

- The message names every viewer of the last `show`, each with `login` and `device`: "LOGIN looks at the camera of this computer, from DEVICE". When `device` is empty, it names only the login. It has a button that ends all views.
- An `open` without a visible message with at least one viewer is answered with `{"ended":{"number","why":"other"}}`, and the camera stays off.
- When the message disappears, the app closes every camera by itself, and then sends `notShown`. After the button it closes them, and then sends `stop`.
- When the connection ends, the app closes every camera and takes the message away.
- A locked screen does not count as hidden, because the owner looks from away. The message is then behind the lock, and the light of the camera is the only sign at the computer. A window that covers the message does not count either.

A picture is a binary message: the format in 4 letters (`MJPG`, `YUYV` or `NV12`), then the number of the opening, the width and the height, each as 4 bytes, big-endian, then the bytes of the picture without gaps between its lines. `YUYV` and `NV12` have the usual range of video, 16 to 235. The node has 10 seconds of patience for `shown`, because the first window of the app can take that long on Windows, and 10 for `opened`. It asks for a camera only after `shown`. A message has at most 16 MB.

## Trying it without a camera

`go build -tags madeupcamera ./cmd/tsyn`, in `server`, builds a node with a moving picture and a second camera that is always in use. It writes who looks to its log and shows no message.
