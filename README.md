enpass-cli
==========

A commandline utility for the Enpass password manager.

Installation
-----
Go get yourself a compiled binary from [the releases page](https://github.com/hazcod/enpass-cli/releases).

CLI Usage
-----
```shell
$ # set an alias to easily reuse
$ alias enp="enpasscli -vault=/my-vault-dir/ -sort"

$ # list anything containing 'twitter' (without password)
$ enp list twitter

$ # show passwords of 'enpass.com'
$ enp show enpass.com

$ # show every field of every entry matching 'github' (incl. TOTP code)
$ enp -detailed show github

$ # copy password of 'reddit.com' entry to clipboard
$ enp copy reddit.com

$ # print password of 'github.com' to stdout, useful for scripting
$ password=$(enp pass github.com)

$ # create a new entry
$ enp -title="My Service" -login="user@example.com" -url="https://example.com" create  # asks for the password
$ printf '%s\n' "$NEW_PASSWORD" | enp -title="My Service" create

$ # edit an existing entry
$ enp -password= edit github.com

$ # move an entry to trash
$ enp trash github.com

$ # restore an entry from trash
$ enp restore github.com

$ # permanently delete a trashed entry
$ enp delete github.com
```

Commands
-----
| Name | Description |
| :---: | --- |
| `list FILTER` | List vault entries matching FILTER without password |
| `show FILTER` | List vault entries matching FILTER with password |
| `copy FILTER` | Copy the password of a vault entry matching FILTER to the clipboard |
| `pass FILTER` | Print the password of a vault entry matching FILTER to stdout |
| `create` | Create a new entry in the vault |
| `edit FILTER` | Edit an existing entry matching FILTER |
| `trash FILTER` | Move an entry matching FILTER to the trash |
| `restore FILTER` | Restore an entry matching FILTER from the trash |
| `delete FILTER` | Permanently delete a trashed entry matching FILTER |
| `dryrun` | Opens the vault without reading anything from it |
| `version` | Print the version |
| `help` | Print the help text |

Flags
-----
| Name | Description |
| :---: | --- |
| `-vault=PATH` | Path to your Enpass vault |
| `-keyfile=PATH` | Path to your Enpass vault keyfile |
| `-type=TYPE` | The type of your card (password, ...) |
| `-log=LEVEL` | The log level (trace, debug, info, warn, error, fatal, panic) |
| `-nonInteractive` | Disable prompts and fail instead |
| `-json` | Output as JSON to stdout |
| `-pin` | Enable Quick Unlock using a PIN |
| `-biometric` | Enable macOS biometric unlock through Keychain |
| `-and` | Combines filters with AND instead of default OR |
| `-exact` | Matches filters against the entire title/subtitle (case-insensitive) instead of as substrings |
| `-sort` | Sort the output by title and username of the `list` and `show` command |
| `-trashed` | Show trashed items in the `list` and `show` command |
| `-detailed` | Show every field of each entry in `list` and `show` instead of only the summary fields (title, login, category, label, type) |
| `-clipboardPrimary` | Use primary X selection instead of clipboard for the `copy` command |
| `-title=TITLE` | Title for `create`/`edit` commands |
| `-login=LOGIN` | Login/username for `create`/`edit` commands |
| `-password=PASSWORD` | Password for `create`/`edit`. Visible to other processes: leave it out on `create`, or pass `-password=` on `edit`, to be prompted or to pipe it on stdin (with `-force` on `edit`) |
| `-url=URL` | URL for `create`/`edit` commands |
| `-notes=NOTES` | Notes for `create`/`edit` commands; an empty `-notes=` on `create` reads them from stdin after the password. `show -json -detailed` reports them |
| `-category=CATEGORY` | Category for `create`/`edit` commands (default: Login) |
| `-backupDir=DIR` | Folder for the vault copies made before every write |
| `-allowRunningApp` | Write although the Enpass app runs |
| `-force` | Skip confirmation prompts for `trash`/`delete` commands |

Backups
-----
Before every `create`, `edit`, `trash`, `restore` and `delete` the vault files are copied, readable by the owner only, into `enpass-cli-backup` in the vault folder, or into `-backupDir`. The newest five copies of a vault are kept. If the copy fails, nothing is written.

To restore, close Enpass, move a `vault.enpassdb-wal` in the vault folder out of the way, and copy the files of one backup back into the vault folder.

Writing and the Enpass app
-----
Close Enpass before `create`, `edit`, `trash`, `restore` or `delete`: they are refused while it runs, because an entry left open in its editor overwrites the change when saved. `-allowRunningApp` writes anyway. With sync set up, the app uploads the change the next time it is unlocked. `delete` keeps an emptied, deleted-marked entry, as the app does, so that a sync does not bring it back.

TOTP fields
-----
With `-detailed`, fields of type `totp` are treated as sensitive: their
secret key is never displayed by the `list` command and the field is masked
the same way passwords are. The `show` command computes the current
[RFC 6238](https://datatracker.ietf.org/doc/html/rfc6238) code for the
field and prints it alongside the secret key. Both bare base32 secrets and
`otpauth://totp/...` URIs (honoring the `period`, `digits` and `algorithm`
parameters) are supported. If the stored value can't be parsed, `show`
prints `<dynamic TOTP value>` instead of a code so the user knows the field
holds a generated value rather than a static one.

Environment Variables
-----
| Name | Description |
| :---: | --- |
| `MASTERPW` | Vault master password (skips the interactive prompt) |
| `ENP_PIN` | PIN value when `-pin` is enabled (skips the PIN prompt) |
| `ENP_PIN_PEPPER` | Pepper mixed into the PIN-derived key |
| `ENP_PIN_ITER_COUNT` | KDF iteration count for the PIN (default: 100000) |

Biometric unlock is available on macOS. On first use, run with `-biometric` and enter your vault master password; after the vault opens, enpass-cli stores the derived database key in Keychain behind Touch ID or the device passcode. Later `-biometric` runs unlock by reading that Keychain item.

Development
-----
```shell
# to run it from code
% go run ./cmd/... -vault=foo list

# to build it yourself
% make build
% ./enpass-cli -vault=foo list
```

Testing Code
-------
```shell
$ go test -v $(go list ./... | grep -v /vendor/)
```

Using the library
-----------------
See the documentation on [pkg.go.dev](https://pkg.go.dev/github.com/hazcod/enpass-cli/pkg/enpass).
