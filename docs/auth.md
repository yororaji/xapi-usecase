# Authentication

## X Developer Console Setup

Configure your X Developer App before running the CLI:

1. Enable OAuth 2.0.
2. Configure the app as a public/native client for this CLI flow.
3. Register the callback URL exactly as `http://127.0.0.1:8765/callback`.
4. If you run login with another `--port`, register the matching callback URL,
   such as `http://127.0.0.1:<port>/callback`.
5. Enable these scopes: `tweet.read`, `users.read`, `bookmark.read`, `offline.access`.
6. Copy the OAuth2 Client ID.

The CLI does not use or store a client secret.

## Login

Set the OAuth2 Client ID, then start the login flow:

```sh
export XAPI_USECASE_CLIENT_ID="your-client-id"
go run ./cmd/xapi-usecase auth login
```

The command prints an authorization URL. Open that URL manually in your browser,
approve the request, and let the browser redirect to the local callback server.

You can pass the client ID directly instead of using the environment variable:

```sh
go run ./cmd/xapi-usecase auth login --client-id "your-client-id"
```

## Login Options

- `--client-id`: OAuth2 Client ID. Overrides `XAPI_USECASE_CLIENT_ID`.
- `--token-file`: Path where the OAuth2 token JSON file is saved.
- `--port`: Local callback port. The registered callback URL must use the same port.
- `--timeout`: Maximum duration to wait for the browser callback.

## Token File

On macOS and Linux, login, bookmarks, search and user-posts share
`$HOME/.config/yororaji/xapi-usecase/token.json`. The CLI ignores
`XDG_CONFIG_HOME` for this default and never searches the previous location.
The token directory uses mode `0700` and the file uses `0600`. Keep it out of
Git and logs. To maintain a separate login, pass the same `--token-file PATH`
to login and subsequent commands. Use a dedicated private directory for it.

The token file contains:

- `access_token`
- `refresh_token`
- `token_type`
- `scope`
- `expires_at`

The token file does not contain:

- `client_id`
- `client_secret`
- `code_verifier`
- `state`

Authenticated commands refresh tokens expiring within five minutes and retry a failed
request once after `401 Unauthorized`. Refresh requires `offline.access` and
`--client-id` or `XAPI_USECASE_CLIENT_ID`; the refreshed token is saved back to the
same file. A valid access token can be used without a client ID.

## Migrate an existing login

If you used the previous default, stop running CLI commands and run this once
from the repository root before logging in again.

```sh
mise run auth:migrate-token
```

The task moves your login, even across filesystems. It verifies that the new
file matches the original byte for byte before removing the old file.
It reads the previous platform default from Go's `os.UserConfigDir()`.

- macOS uses `$HOME/Library/Application Support/xapi-usecase/token.json`.
- Linux uses `${XDG_CONFIG_HOME:-$HOME/.config}/xapi-usecase/token.json`.
  Run the task with the same environment you used for the previous login.

The task exits successfully and prints one line explaining the result. If
neither file exists, it reports `No OAuth token to migrate.` You can
[log in](#login) when ready. If only the new file exists or the paths share
a location, the task reports why no move is needed.

A conflict or filesystem error returns a nonzero status. Follow the diagnostic
and rerun the task before using the CLI.
It removes the old file when both files match and keeps the login if both
paths refer to the same directory. A different destination stops the task
and preserves both files.

To use the previous CLI after migrating, point it at the moved file. For
example, from the previous version's repository root run

```sh
go run ./cmd/xapi-usecase bookmarks list --token-file "$HOME/.config/yororaji/xapi-usecase/token.json"
```
