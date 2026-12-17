# Synchronet remote realms

The compatibility target is the TLS protocol in Synchronet's
[LORD data server][server] at the revision recorded in
`ref/synchronet/REVISION`. Go boards share warrior records, online presence,
mail, news, inn conversations, and supported realm state. Each account
still belongs to its home board. Remote play covers registration and
returning warriors, Town Square, equipment, banking, forest play, and
other character progression. The scope excludes player duels, remote IGM execution, and winning or resetting a remote realm.

[server]: https://github.com/SynchronetBBS/sbbs/blob/997a8f09f6ba1010f00a3da5784bdbebd92c8980/xtrn/lord/lordsrv.js

## Protocol

Commands and reply headers are terminated by CRLF. Commands carrying
data put the byte length on the command line, then send that many bytes
followed by CRLF. Player and state payloads are JSON using the original
record field names. The original protocol treats data as eight-bit
strings. LORD sends text as UTF-8 JSON strings. It reads each string from
the server as UTF-8, or as CP437 bytes when it is not valid UTF-8 (records
written by the original server or by boards from before UTF-8).

| Area | Commands |
|---|---|
| Authentication and presence | `Auth user password`, `SetPlayer record`, socket close |
| Characters | `RecordCount`, `GetPlayer record`, `NewPlayer`, `PutPlayer record length` |
| Shared state | `GetState`, `NewHero`, `SethMarried`, `VioletMarried`, `Marry`, `Divorce`, `GetForestGold`, `AddForestGold` |
| Mail and news | `CheckMail`, `GetMail`, `WriteMail`, `KillMail`, `GetLogFrom`, `GetLogRange`, `LogEntry` |
| Conversation | `GetConversation`, `AddToConversation` |

The server tags records with their owning BBS, returns `Yours` in each
snapshot, and allows only that BBS to save a warrior. `SetPlayer` reserves
the record for the lifetime of the authenticated connection. The server
clears presence on disconnect. The protocol allocates and writes records
in separate requests, so interrupted creation can leave an empty slot and
the legacy server cannot enforce name uniqueness atomically across boards.
`PutPlayer` replaces the full record. The Go client refreshes it before
sending an update and keeps unrelated fields from the latest snapshot.
The legacy protocol provides no cross-board compare-and-swap operation.

## Configuration

Start the door with its normal command and a dedicated world directory per
board and realm. Set these keys in that world's `lord.ini`.

```ini
GameServer=realm.example.net.57038
GameUser=BOARD_ONE
GamePassword=board-specific-password
;GameServerCA=realm-ca.pem
```

Use the server's exact board user and its provisioned password. Configure
each board with a distinct server user. LORD accepts the upstream
`host.port` form and conventional `host:port`. If the server uses a private
CA or a self-signed certificate, add its PEM certificate with
`GameServerCA`. The certificate must match the hostname. A failed
connection returns the caller to the BBS. LORD does not fall back to a
local player database or retry a write whose result is unknown.

The server owns player records and shared data. Each board keeps its
maintenance day counter in its dedicated world directory. Go-created
warriors use the Afterbaud launch account key. An operator migrating an
older Synchronet record must verify ownership and set its `real_name`
to the corresponding Go launch key. See the
[account recovery format](AFTERBAUD_INTEGRATION.md#recover-a-warrior-created-before-long-account-keys-were-supported).
Worlds with no `GameServer` retain the local-file setup.
